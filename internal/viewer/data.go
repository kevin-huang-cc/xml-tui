package viewer

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
)

const (
	minColumnWidth    = 6
	maxColumnWidth    = 80
	columnSampleLimit = 200
	headerTableName   = "PROJECT"
)

type FileData struct {
	Path    string
	Name    string
	Project *Project
	Tables  []TableData
}

type TableData struct {
	Name           string
	Columns        []string
	RowNumberWidth int
	ColumnWidths   []int
	ContentWidth   int
	rawRows        [][]string
}

func LoadFile(path string) (*FileData, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	project := &Project{}
	if err := DecodeMSPDI(file, project); err != nil {
		return nil, err
	}

	tables := buildTables(project)

	return &FileData{
		Path:    path,
		Name:    filepath.Base(path),
		Project: project,
		Tables:  tables,
	}, nil
}

func buildTables(p *Project) []TableData {
	tables := []TableData{
		buildProjectTable(p),
		flattenSlice("Tasks", p.Tasks),
		flattenSlice("Resources", p.Resources),
		flattenSlice("Assignments", p.Assignments),
		flattenSlice("Calendars", p.Calendars),
		flattenChildSlice("CalendarExceptions", p.Calendars,
			[]string{"CalendarUID", "CalendarName"},
			func(c Calendar) (parent []string, children any) {
				return []string{strconv.Itoa(c.UID), c.Name}, c.Exceptions
			}),
		flattenChildSlice("CalendarWeekDays", p.Calendars,
			[]string{"CalendarUID", "CalendarName"},
			func(c Calendar) ([]string, any) {
				return []string{strconv.Itoa(c.UID), c.Name}, c.WeekDays
			}),
		flattenChildSlice("PredecessorLinks", p.Tasks,
			[]string{"TaskUID", "TaskID", "TaskName"},
			func(t Task) ([]string, any) {
				return []string{strconv.Itoa(t.UID), strconv.Itoa(t.ID), t.Name}, t.PredecessorLinks
			}),
		flattenChildSlice("TaskBaselines", p.Tasks,
			[]string{"TaskUID", "TaskID", "TaskName"},
			func(t Task) ([]string, any) {
				return []string{strconv.Itoa(t.UID), strconv.Itoa(t.ID), t.Name}, t.Baselines
			}),
		flattenChildSlice("ResourceBaselines", p.Resources,
			[]string{"ResourceUID", "ResourceName"},
			func(r Resource) ([]string, any) {
				return []string{strconv.Itoa(r.UID), r.Name}, r.Baselines
			}),
		flattenChildSlice("AssignmentBaselines", p.Assignments,
			[]string{"AssignmentUID", "TaskUID", "ResourceUID"},
			func(a Assignment) ([]string, any) {
				return []string{strconv.Itoa(a.UID), strconv.Itoa(a.TaskUID), strconv.Itoa(a.ResourceUID)}, a.Baselines
			}),
		flattenSlice("Views", p.Views),
		flattenSlice("Filters", p.Filters),
		flattenSlice("Groups", p.Groups),
		flattenSlice("Tables", p.TableRefs),
		flattenSlice("BoardColumns", p.BoardColumns),
		flattenSlice("Sprints", p.Sprints),
	}

	final := make([]TableData, 0, len(tables))
	for _, t := range tables {
		t.finalizeLayout()
		final = append(final, t)
	}
	return final
}

func buildProjectTable(p *Project) TableData {
	cols, vals := flattenStruct(reflect.ValueOf(*p))
	rows := make([][]string, 0, len(cols))
	for i, name := range cols {
		rows = append(rows, []string{name, vals[i]})
	}
	return TableData{
		Name:    headerTableName,
		Columns: []string{"field", "value"},
		rawRows: rows,
	}
}

// flattenSlice builds a TableData from a slice of structs. The slice element
// type drives the column order. Slice fields on the element are skipped
// (those are emitted as their own tables via flattenChildSlice).
func flattenSlice(name string, slice any) TableData {
	v := reflect.ValueOf(slice)
	if v.Kind() != reflect.Slice {
		return TableData{Name: name}
	}

	elemType := v.Type().Elem()
	columns := scalarColumnsOf(elemType)
	rows := make([][]string, 0, v.Len())
	for i := 0; i < v.Len(); i++ {
		_, values := flattenStruct(v.Index(i))
		rows = append(rows, values)
	}

	return TableData{
		Name:    name,
		Columns: columns,
		rawRows: rows,
	}
}

// flattenChildSlice expands a child slice across many parents, prefixing each
// row with the parent's key columns.
func flattenChildSlice[P any](name string, parents []P, parentCols []string, extract func(P) ([]string, any)) TableData {
	var childCols []string
	var rows [][]string

	for _, parent := range parents {
		parentVals, child := extract(parent)
		cv := reflect.ValueOf(child)
		if cv.Kind() != reflect.Slice || cv.Len() == 0 {
			continue
		}
		if childCols == nil {
			childCols = scalarColumnsOf(cv.Type().Elem())
		}
		for i := 0; i < cv.Len(); i++ {
			_, values := flattenStruct(cv.Index(i))
			row := make([]string, 0, len(parentCols)+len(values))
			row = append(row, parentVals...)
			row = append(row, values...)
			rows = append(rows, row)
		}
	}

	if childCols == nil {
		// no rows; still infer columns from the type for an empty table
		var zero P
		_, child := extract(zero)
		if cv := reflect.ValueOf(child); cv.Kind() == reflect.Slice {
			childCols = scalarColumnsOf(cv.Type().Elem())
		}
	}

	cols := append(append([]string{}, parentCols...), childCols...)
	return TableData{Name: name, Columns: cols, rawRows: rows}
}

// scalarColumnsOf returns the xml-tag local-names of a struct's scalar fields,
// in declaration order. Slice fields are excluded.
func scalarColumnsOf(t reflect.Type) []string {
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}
	cols := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		if field.Type.Kind() == reflect.Slice {
			continue
		}
		cols = append(cols, fieldName(field))
	}
	return cols
}

func flattenStruct(v reflect.Value) ([]string, []string) {
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	t := v.Type()
	cols := make([]string, 0, t.NumField())
	vals := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		if field.Type.Kind() == reflect.Slice {
			continue
		}
		cols = append(cols, fieldName(field))
		vals = append(vals, formatValue(v.Field(i)))
	}
	return cols, vals
}

func fieldName(f reflect.StructField) string {
	tag := f.Tag.Get("xml")
	if tag == "" {
		return f.Name
	}
	// xml tag may be "Local>Child" or "Local,attr"; take the leaf local name.
	if idx := strings.IndexAny(tag, ",>"); idx >= 0 {
		tag = tag[:idx]
	}
	if tag == "" || tag == "-" {
		return f.Name
	}
	return tag
}

func formatValue(v reflect.Value) string {
	switch val := v.Interface().(type) {
	case Time:
		return val.String()
	case Duration:
		return val.String()
	case Bool:
		return val.String()
	case TimePeriod:
		from := val.FromDate.String()
		to := val.ToDate.String()
		if from == "" && to == "" {
			return ""
		}
		return from + " → " + to
	}
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Bool:
		if v.Bool() {
			return "true"
		}
		return "false"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64)
	case reflect.Struct:
		return fmt.Sprintf("%v", v.Interface())
	}
	return fmt.Sprintf("%v", v.Interface())
}

func (t TableData) RowCount() int {
	return len(t.rawRows)
}

func (t TableData) ColumnCount() int {
	return len(t.Columns)
}

func (t TableData) Cell(row, col int) string {
	if row < 0 || row >= len(t.rawRows) || col < 0 || col >= len(t.Columns) {
		return ""
	}
	if col >= len(t.rawRows[row]) {
		return ""
	}
	return t.rawRows[row][col]
}

func (t TableData) maxHorizontalOffset(visibleWidth int) int {
	if visibleWidth <= 0 || t.ContentWidth <= visibleWidth {
		return 0
	}
	return t.ContentWidth - visibleWidth
}

func (t *TableData) finalizeLayout() {
	t.RowNumberWidth = max(3, len(strconv.Itoa(max(1, t.RowCount()))))
	t.ColumnWidths = make([]int, len(t.Columns))

	sampleRows := min(t.RowCount(), columnSampleLimit)
	for col, name := range t.Columns {
		width := max(minColumnWidth, runeLen(name))
		for row := 0; row < sampleRows; row++ {
			width = max(width, runeLen(t.Cell(row, col)))
		}
		t.ColumnWidths[col] = min(width, maxColumnWidth)
	}

	if len(t.Columns) == 0 {
		t.ContentWidth = 0
		return
	}

	width := 0
	for i, colWidth := range t.ColumnWidths {
		width += colWidth
		if i > 0 {
			width += 3
		}
	}
	t.ContentWidth = width
}
