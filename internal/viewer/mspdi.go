package viewer

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// MSPDI types live in this file so the viewer's parser is self-contained, like
// the XER parser in xer-tui. The shape mirrors syncify/pkg/xml but stays local.

type Project struct {
	SaveVersion int    `xml:"SaveVersion"`
	BuildNumber string `xml:"BuildNumber"`
	Name        string `xml:"Name"`
	GUID        string `xml:"GUID"`
	Title       string `xml:"Title"`
	Subject     string `xml:"Subject"`
	Category    string `xml:"Category"`
	Company     string `xml:"Company"`
	Manager     string `xml:"Manager"`
	Author      string `xml:"Author"`

	CreationDate         Time `xml:"CreationDate"`
	ExtendedCreationDate Time `xml:"ExtendedCreationDate"`
	LastSaved            Time `xml:"LastSaved"`
	StartDate            Time `xml:"StartDate"`
	FinishDate           Time `xml:"FinishDate"`
	CurrentDate          Time `xml:"CurrentDate"`
	NewTaskStartDate     Time `xml:"NewTaskStartDate"`
	StatusDate           Time `xml:"StatusDate"`

	ScheduleFromStart        Bool    `xml:"ScheduleFromStart"`
	FYStartDate              int     `xml:"FYStartDate"`
	CriticalSlackLimit       int     `xml:"CriticalSlackLimit"`
	CurrencyDigits           int     `xml:"CurrencyDigits"`
	CurrencySymbol           string  `xml:"CurrencySymbol"`
	CurrencyCode             string  `xml:"CurrencyCode"`
	CurrencySymbolPosition   int     `xml:"CurrencySymbolPosition"`
	CalendarUID              int     `xml:"CalendarUID"`
	DefaultStartTime         string  `xml:"DefaultStartTime"`
	DefaultFinishTime        string  `xml:"DefaultFinishTime"`
	MinutesPerDay            int     `xml:"MinutesPerDay"`
	MinutesPerWeek           int     `xml:"MinutesPerWeek"`
	DaysPerMonth             int     `xml:"DaysPerMonth"`
	DefaultTaskType          int     `xml:"DefaultTaskType"`
	DefaultFixedCostAccrual  int     `xml:"DefaultFixedCostAccrual"`
	DefaultStandardRate      float64 `xml:"DefaultStandardRate"`
	DefaultOvertimeRate      float64 `xml:"DefaultOvertimeRate"`
	DurationFormat           int     `xml:"DurationFormat"`
	WorkFormat               int     `xml:"WorkFormat"`
	WeekStartDay             int     `xml:"WeekStartDay"`

	Views        []View        `xml:"Views>View"`
	Filters      []Filter      `xml:"Filters>Filter"`
	Groups       []Group       `xml:"Groups>Group"`
	TableRefs    []TableRef    `xml:"Tables>Table"`
	Calendars    []Calendar    `xml:"Calendars>Calendar"`
	Tasks        []Task        `xml:"Tasks>Task"`
	Resources    []Resource    `xml:"Resources>Resource"`
	Assignments  []Assignment  `xml:"Assignments>Assignment"`
	BoardColumns []BoardColumn `xml:"BoardColumns>BoardColumn"`
	Sprints      []Sprint      `xml:"Sprints>Sprint"`
}

type View struct {
	Name         string `xml:"Name"`
	IsCustomized Bool   `xml:"IsCustomized"`
}

type Filter struct {
	Name string `xml:"Name"`
}

type Group struct {
	Name string `xml:"Name"`
}

type TableRef struct {
	Name         string `xml:"Name"`
	IsCustomized Bool   `xml:"IsCustomized"`
}

type Calendar struct {
	UID                int         `xml:"UID"`
	GUID               string      `xml:"GUID"`
	Name               string      `xml:"Name"`
	IsBaseCalendar     Bool        `xml:"IsBaseCalendar"`
	IsBaselineCalendar Bool        `xml:"IsBaselineCalendar"`
	BaseCalendarUID    int         `xml:"BaseCalendarUID"`
	WeekDays           []WeekDay   `xml:"WeekDays>WeekDay"`
	Exceptions         []Exception `xml:"Exceptions>Exception"`
}

type Exception struct {
	Name                 string        `xml:"Name"`
	Type                 int           `xml:"Type"`
	DayWorking           Bool          `xml:"DayWorking"`
	EnteredByOccurrences Bool          `xml:"EnteredByOccurrences"`
	Occurrences          int           `xml:"Occurrences"`
	TimePeriod           TimePeriod    `xml:"TimePeriod"`
	WorkingTimes         []WorkingTime `xml:"WorkingTimes>WorkingTime"`
}

type TimePeriod struct {
	FromDate Time `xml:"FromDate"`
	ToDate   Time `xml:"ToDate"`
}

type WeekDay struct {
	DayType      int           `xml:"DayType"`
	DayWorking   Bool          `xml:"DayWorking"`
	WorkingTimes []WorkingTime `xml:"WorkingTimes>WorkingTime"`
}

type WorkingTime struct {
	FromTime string `xml:"FromTime"`
	ToTime   string `xml:"ToTime"`
}

type Task struct {
	UID                     int      `xml:"UID"`
	ID                      int      `xml:"ID"`
	GUID                    string   `xml:"GUID"`
	Name                    string   `xml:"Name"`
	Type                    int      `xml:"Type"`
	IsNull                  Bool     `xml:"IsNull"`
	CreateDate              Time     `xml:"CreateDate"`
	WBS                     string   `xml:"WBS"`
	OutlineNumber           string   `xml:"OutlineNumber"`
	OutlineLevel            int      `xml:"OutlineLevel"`
	Priority                int      `xml:"Priority"`
	Start                   Time     `xml:"Start"`
	Finish                  Time     `xml:"Finish"`
	Duration                Duration `xml:"Duration"`
	DurationFormat          int      `xml:"DurationFormat"`
	Work                    Duration `xml:"Work"`
	Stop                    Time     `xml:"Stop"`
	Resume                  Time     `xml:"Resume"`
	ResumeValid             Bool     `xml:"ResumeValid"`
	EffortDriven            Bool     `xml:"EffortDriven"`
	Recurring               Bool     `xml:"Recurring"`
	OverAllocated           Bool     `xml:"OverAllocated"`
	Estimated               Bool     `xml:"Estimated"`
	Milestone               Bool     `xml:"Milestone"`
	Summary                 Bool     `xml:"Summary"`
	Critical                Bool     `xml:"Critical"`
	IsSubproject            Bool     `xml:"IsSubproject"`
	ExternalTask            Bool     `xml:"ExternalTask"`
	EarlyStart              Time     `xml:"EarlyStart"`
	EarlyFinish             Time     `xml:"EarlyFinish"`
	LateStart               Time     `xml:"LateStart"`
	LateFinish              Time     `xml:"LateFinish"`
	StartVariance           int      `xml:"StartVariance"`
	FinishVariance          int      `xml:"FinishVariance"`
	WorkVariance            float64  `xml:"WorkVariance"`
	FreeSlack               int      `xml:"FreeSlack"`
	TotalSlack              int      `xml:"TotalSlack"`
	FixedCost               float64  `xml:"FixedCost"`
	FixedCostAccrual        int      `xml:"FixedCostAccrual"`
	PercentComplete         int      `xml:"PercentComplete"`
	PercentWorkComplete     int      `xml:"PercentWorkComplete"`
	PhysicalPercentComplete int      `xml:"PhysicalPercentComplete"`
	Cost                    float64  `xml:"Cost"`
	OvertimeCost            float64  `xml:"OvertimeCost"`
	OvertimeWork            Duration `xml:"OvertimeWork"`
	ActualStart             Time     `xml:"ActualStart"`
	ActualFinish            Time     `xml:"ActualFinish"`
	ActualDuration          Duration `xml:"ActualDuration"`
	ActualCost              float64  `xml:"ActualCost"`
	ActualWork              Duration `xml:"ActualWork"`
	RegularWork             Duration `xml:"RegularWork"`
	RemainingDuration       Duration `xml:"RemainingDuration"`
	RemainingCost           float64  `xml:"RemainingCost"`
	RemainingWork           Duration `xml:"RemainingWork"`
	ACWP                    float64  `xml:"ACWP"`
	BCWP                    float64  `xml:"BCWP"`
	BCWS                    float64  `xml:"BCWS"`
	CV                      float64  `xml:"CV"`
	ConstraintType          int      `xml:"ConstraintType"`
	ConstraintDate          Time     `xml:"ConstraintDate"`
	CalendarUID             int      `xml:"CalendarUID"`
	StartSlack              int      `xml:"StartSlack"`
	FinishSlack             int      `xml:"FinishSlack"`
	EarnedValueMethod       int      `xml:"EarnedValueMethod"`
	HideBar                 Bool     `xml:"HideBar"`
	Rollup                  Bool     `xml:"Rollup"`
	IsPublished             Bool     `xml:"IsPublished"`
	Active                  Bool     `xml:"Active"`
	Manual                  Bool     `xml:"Manual"`
	ManualStart             Time     `xml:"ManualStart"`
	ManualFinish            Time     `xml:"ManualFinish"`
	ManualDuration          Duration `xml:"ManualDuration"`

	PredecessorLinks []PredecessorLink `xml:"PredecessorLink"`
	Baselines        []TaskBaseline    `xml:"Baseline"`
}

type TaskBaseline struct {
	Number   int      `xml:"Number"`
	Start    Time     `xml:"Start"`
	Finish   Time     `xml:"Finish"`
	Duration Duration `xml:"Duration"`
	Work     Duration `xml:"Work"`
	Cost     float64  `xml:"Cost"`
	BCWS     float64  `xml:"BCWS"`
	BCWP     float64  `xml:"BCWP"`
}

type PredecessorLink struct {
	PredecessorUID int  `xml:"PredecessorUID"`
	Type           int  `xml:"Type"`
	CrossProject   Bool `xml:"CrossProject"`
	LinkLag        int  `xml:"LinkLag"`
	LagFormat      int  `xml:"LagFormat"`
}

type Resource struct {
	UID                 int      `xml:"UID"`
	ID                  int      `xml:"ID"`
	GUID                string   `xml:"GUID"`
	Name                string   `xml:"Name"`
	Type                int      `xml:"Type"`
	IsNull              Bool     `xml:"IsNull"`
	Initials            string   `xml:"Initials"`
	MaxUnits            float64  `xml:"MaxUnits"`
	PeakUnits           float64  `xml:"PeakUnits"`
	OverAllocated       Bool     `xml:"OverAllocated"`
	StandardRate        float64  `xml:"StandardRate"`
	OvertimeRate        float64  `xml:"OvertimeRate"`
	Cost                float64  `xml:"Cost"`
	CostPerUse          float64  `xml:"CostPerUse"`
	OvertimeCost        float64  `xml:"OvertimeCost"`
	RegularWork         Duration `xml:"RegularWork"`
	OvertimeWork        Duration `xml:"OvertimeWork"`
	ActualCost          float64  `xml:"ActualCost"`
	ActualWork          Duration `xml:"ActualWork"`
	RemainingCost       float64  `xml:"RemainingCost"`
	RemainingWork       Duration `xml:"RemainingWork"`
	Work                Duration `xml:"Work"`
	WorkVariance        float64  `xml:"WorkVariance"`
	ACWP                float64  `xml:"ACWP"`
	BCWP                float64  `xml:"BCWP"`
	BCWS                float64  `xml:"BCWS"`
	CV                  float64  `xml:"CV"`
	SV                  float64  `xml:"SV"`
	PercentWorkComplete int      `xml:"PercentWorkComplete"`
	AccrueAt            int      `xml:"AccrueAt"`
	BookingType         int      `xml:"BookingType"`
	CalendarUID         int      `xml:"CalendarUID"`
	IsBudget            Bool     `xml:"IsBudget"`
	IsCostResource      Bool     `xml:"IsCostResource"`
	IsGeneric           Bool     `xml:"IsGeneric"`
	IsInactive          Bool     `xml:"IsInactive"`
	CreationDate        Time     `xml:"CreationDate"`

	Baselines []ResourceBaseline `xml:"Baseline"`
}

type ResourceBaseline struct {
	Number int      `xml:"Number"`
	Work   Duration `xml:"Work"`
	Cost   float64  `xml:"Cost"`
	BCWS   float64  `xml:"BCWS"`
	BCWP   float64  `xml:"BCWP"`
}

type Assignment struct {
	UID                 int      `xml:"UID"`
	GUID                string   `xml:"GUID"`
	TaskUID             int      `xml:"TaskUID"`
	ResourceUID         int      `xml:"ResourceUID"`
	PercentWorkComplete int      `xml:"PercentWorkComplete"`
	ActualCost          float64  `xml:"ActualCost"`
	ActualWork          Duration `xml:"ActualWork"`
	ActualStart         Time     `xml:"ActualStart"`
	ActualFinish        Time     `xml:"ActualFinish"`
	ActualOvertimeCost  float64  `xml:"ActualOvertimeCost"`
	ActualOvertimeWork  Duration `xml:"ActualOvertimeWork"`
	ACWP                float64  `xml:"ACWP"`
	Cost                float64  `xml:"Cost"`
	CostRateTable       int      `xml:"CostRateTable"`
	CostVariance        float64  `xml:"CostVariance"`
	CreationDate        Time     `xml:"CreationDate"`
	Delay               int      `xml:"Delay"`
	Finish              Time     `xml:"Finish"`
	FinishVariance      int      `xml:"FinishVariance"`
	Milestone           Bool     `xml:"Milestone"`
	Overallocated       Bool     `xml:"Overallocated"`
	OvertimeCost        float64  `xml:"OvertimeCost"`
	OvertimeWork        Duration `xml:"OvertimeWork"`
	RegularWork         Duration `xml:"RegularWork"`
	RemainingCost       float64  `xml:"RemainingCost"`
	RemainingWork       Duration `xml:"RemainingWork"`
	Start               Time     `xml:"Start"`
	Stop                Time     `xml:"Stop"`
	Resume              Time     `xml:"Resume"`
	StartVariance       int      `xml:"StartVariance"`
	Units               float64  `xml:"Units"`
	VAC                 float64  `xml:"VAC"`
	Work                Duration `xml:"Work"`
	WorkContour         int      `xml:"WorkContour"`
	BCWS                float64  `xml:"BCWS"`
	BCWP                float64  `xml:"BCWP"`
	BudgetCost          float64  `xml:"BudgetCost"`
	BudgetWork          Duration `xml:"BudgetWork"`
	CV                  float64  `xml:"CV"`
	WorkVariance        float64  `xml:"WorkVariance"`

	Baselines []AssignmentBaseline `xml:"Baseline"`
}

type AssignmentBaseline struct {
	Number int      `xml:"Number"`
	Start  Time     `xml:"Start"`
	Finish Time     `xml:"Finish"`
	Work   Duration `xml:"Work"`
	Cost   float64  `xml:"Cost"`
	BCWS   float64  `xml:"BCWS"`
	BCWP   float64  `xml:"BCWP"`
}

type BoardColumn struct {
	UID  int    `xml:"UID"`
	ID   int    `xml:"ID"`
	GUID string `xml:"GUID"`
	Name string `xml:"Name"`
}

type Sprint struct {
	UID           int      `xml:"UID"`
	ID            int      `xml:"ID"`
	GUID          string   `xml:"GUID"`
	Name          string   `xml:"Name"`
	Start         Time     `xml:"Start"`
	Finish        Time     `xml:"Finish"`
	Duration      Duration `xml:"Duration"`
	DurationUnits int      `xml:"DurationUnits"`
}

// Time wraps time.Time and decodes MSPDI naive timestamps like
// "2026-03-13T08:00:00". The "0" sentinel that MSPDI uses for missing dates is
// treated as zero value.
type Time struct {
	time.Time
	Raw string
}

const mspdiTimeLayout = "2006-01-02T15:04:05"

func (t *Time) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := d.DecodeElement(&s, &start); err != nil {
		return err
	}
	return t.parse(s)
}

func (t *Time) UnmarshalXMLAttr(attr xml.Attr) error { return t.parse(attr.Value) }

func (t *Time) parse(s string) error {
	s = strings.TrimSpace(s)
	t.Raw = s
	if s == "" || s == "0" {
		return nil
	}
	parsed, err := time.Parse(mspdiTimeLayout, s)
	if err != nil {
		return nil
	}
	t.Time = parsed
	return nil
}

func (t Time) String() string {
	if t.Time.IsZero() {
		return ""
	}
	return t.Format(mspdiTimeLayout)
}

// Bool decodes MSPDI's "0"/"1" boolean encoding.
type Bool bool

func (b *Bool) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := d.DecodeElement(&s, &start); err != nil {
		return err
	}
	*b = Bool(strings.TrimSpace(s) == "1")
	return nil
}

func (b Bool) String() string {
	if b {
		return "1"
	}
	return "0"
}

// Duration decodes ISO-8601 durations as written by MSPDI ("PT8H0M0S",
// "P1DT4H"). Calendar-aware conversion is not attempted; we present the raw
// wire string in the viewer.
type Duration struct {
	time.Duration
	Raw string
}

func (d *Duration) UnmarshalXML(dec *xml.Decoder, start xml.StartElement) error {
	var s string
	if err := dec.DecodeElement(&s, &start); err != nil {
		return err
	}
	return d.parse(s)
}

func (d *Duration) parse(s string) error {
	s = strings.TrimSpace(s)
	d.Raw = s
	if s == "" {
		return nil
	}
	if !strings.HasPrefix(s, "P") {
		return nil
	}
	rest := s[1:]
	var total time.Duration
	if i := strings.Index(rest, "T"); i >= 0 {
		days, _, err := parseDays(rest[:i])
		if err == nil {
			total += days
		}
		td, _ := parseTimePortion(rest[i+1:])
		total += td
	} else {
		days, _, _ := parseDays(rest)
		total += days
	}
	d.Duration = total
	return nil
}

func (d Duration) String() string {
	if d.Raw != "" {
		return d.Raw
	}
	if d.Duration == 0 {
		return ""
	}
	return d.Duration.String()
}

func parseDays(s string) (time.Duration, string, error) {
	if s == "" {
		return 0, "", nil
	}
	if i := strings.Index(s, "D"); i >= 0 {
		n, err := strconv.ParseFloat(s[:i], 64)
		if err != nil {
			return 0, "", fmt.Errorf("duration days %q: %w", s[:i], err)
		}
		return time.Duration(n * float64(24*time.Hour)), s[i+1:], nil
	}
	return 0, s, nil
}

func parseTimePortion(s string) (time.Duration, error) {
	var total time.Duration
	for _, unit := range []struct {
		suffix byte
		scale  time.Duration
	}{{'H', time.Hour}, {'M', time.Minute}, {'S', time.Second}} {
		i := strings.IndexByte(s, unit.suffix)
		if i < 0 {
			continue
		}
		n, err := strconv.ParseFloat(s[:i], 64)
		if err != nil {
			return 0, err
		}
		total += time.Duration(n * float64(unit.scale))
		s = s[i+1:]
	}
	return total, nil
}

// DecodeMSPDI parses an MSPDI stream into a Project.
func DecodeMSPDI(r io.Reader, p *Project) error {
	dec := xml.NewDecoder(r)
	if err := dec.Decode(p); err != nil {
		return fmt.Errorf("mspdi: decode: %w", err)
	}
	return nil
}
