package database

import (
	"fmt"
	"os"

	"gorm.io/gorm"
)

const DefaultRouteSegmentTrendPeriod = "365"

type Profile struct {
	Model

	User *User `gorm:"foreignKey:UserID" json:"-"` // The user who owns this profile

	PreferredUnits UserPreferredUnits `gorm:"serializer:json" json:"preferredUnits"` // The user's preferred units

	Language            string             `form:"language" json:"language"`                                           // The user's preferred language
	Theme               string             `form:"theme" json:"theme"`                                                 // The user's preferred color scheme
	TotalsShow          WorkoutTypeList    `gorm:"serializer:json" form:"totals_show" json:"totals_show"`              // What workout types of totals to show
	Timezone            string             `form:"timezone" json:"timezone"`                                           // The user's preferred timezone
	AutoImportDirectory string             `form:"auto_import_directory" json:"auto_import_directory"`                 // The user's preferred directory for auto-import
	UserID              uint64             `json:"userID"`                                                             // The ID of the user who owns this profile
	APIActive           bool               `form:"api_active" json:"api_active"`                                       // Whether the user's API key is active
	SocialsDisabled     bool               `form:"socials_disabled" json:"socials_disabled"`                           // Whether social sharing buttons are disabled when viewing a workout
	PreferFullDate      bool               `form:"prefer_full_date" json:"prefer_full_date"`                           // Whether to show full dates in the workout details
	ShowTabs            bool               `form:"show_tabs" json:"show_tabs"`                                         // Whether to show tabs in web UI
	ShareMeasurements   bool               `form:"share_measurements" json:"share_measurements"`                       // Whether others may see this user's body measurements
	RouteSegmentConfig  RouteSegmentConfig `gorm:"embedded;embeddedPrefix:route_segment_" json:"route_segment_config"` // Configuration for route segment visualization
}

type UserPreferredUnits struct {
	SpeedRaw     string `form:"speed" json:"speed"`         // The user's preferred speed unit
	DistanceRaw  string `form:"distance" json:"distance"`   // The user's preferred distance unit
	ElevationRaw string `form:"elevation" json:"elevation"` // The user's preferred elevation unit
	WeightRaw    string `form:"weight" json:"weight"`       // The user's preferred weight unit
	HeightRaw    string `form:"height" json:"height"`       // The user's preferred height unit
}

type RouteSegmentConfig struct {
	TrendPeriod         string `json:"trend_period"`                              // The default period for trend calculations
	TrendBreakDetection bool   `gorm:"default:true" json:"trend_break_detection"` // Whether trend break detection is enabled by default
}

func (c *RouteSegmentConfig) Validate() {
	if c == nil {
		return
	}

	switch c.TrendPeriod {
	case "all", "365", "90", "30", "year":
	default:
		c.TrendPeriod = DefaultRouteSegmentTrendPeriod
	}
}

func (c RouteSegmentConfig) TrendPeriodOrDefault() string {
	c.Validate()

	return c.TrendPeriod
}

func (u UserPreferredUnits) Tempo(wt *WorkoutType) string {
	if wt != nil && wt.IsNautical() {
		return "min/nm"
	}

	return "min/" + u.Distance(wt)
}

func (u UserPreferredUnits) Power() string {
	return "W"
}

func (u UserPreferredUnits) Calories() string {
	return "kcal"
}

func (u UserPreferredUnits) HeartRate() string {
	return "bpm"
}

func unitOr(raw, allowed, fallback string) string {
	if raw == allowed {
		return allowed
	}

	return fallback
}

func (u UserPreferredUnits) Height() string {
	return unitOr(u.HeightRaw, "in", "cm")
}

func (u UserPreferredUnits) Temperature() string {
	return "°C"
}

func (u UserPreferredUnits) Cadence() string {
	return "spm"
}

func (u UserPreferredUnits) Elevation() string {
	return unitOr(u.ElevationRaw, "ft", "m")
}

func (u UserPreferredUnits) Weight() string {
	return unitOr(u.WeightRaw, "lbs", "kg")
}

func (u UserPreferredUnits) Distance(wt *WorkoutType) string {
	if wt != nil && wt.IsNautical() {
		return "nm"
	}

	return unitOr(u.DistanceRaw, "mi", "km")
}

func (u UserPreferredUnits) Speed(wt *WorkoutType) string {
	if wt != nil && wt.IsNautical() {
		return "kn"
	}

	return unitOr(u.SpeedRaw, "mph", "km/h")
}

func (p *Profile) ResetBools() {
	p.PreferFullDate = false
	p.ShowTabs = false
	p.APIActive = false
	p.SocialsDisabled = false
	p.ShareMeasurements = false
}

func (p *Profile) Save(db *gorm.DB) error {
	return db.Save(p).Error
}

func (p *Profile) BeforeSave(_ *gorm.DB) error {
	p.RouteSegmentConfig.Validate()
	p.TotalsShow.Sanitize()

	if len(p.TotalsShow) == 0 {
		p.TotalsShow = WorkoutTypeList{WorkoutTypeAutoDetect}
	}

	return nil
}

func (p *Profile) RouteSegmentTrendPeriodOrDefault() string {
	if p == nil {
		return DefaultRouteSegmentTrendPeriod
	}

	return p.RouteSegmentConfig.TrendPeriodOrDefault()
}

func (p *Profile) CanImportFromDirectory() (bool, error) {
	if p == nil {
		return false, nil
	}

	if p.AutoImportDirectory == "" {
		return false, nil
	}

	info, err := os.Stat(p.AutoImportDirectory)
	if err != nil {
		return false, err
	}

	if !info.IsDir() {
		return false, fmt.Errorf("%v is not a directory", p.AutoImportDirectory)
	}

	return true, nil
}
