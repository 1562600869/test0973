package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var validBehaviors = map[string]bool{
	"觅食": true,
	"飞行": true,
	"停栖": true,
	"鸣叫": true,
	"梳羽": true,
}

var validHabitats = map[string]bool{
	"湿地": true,
	"森林": true,
	"农田": true,
	"城市": true,
	"海岸": true,
	"山地": true,
}

type Sighting struct {
	ID        int    `json:"id"`
	Species   string `json:"species"`
	Location  string `json:"location"`
	Date      string `json:"date"`
	Count     int    `json:"count"`
	Behavior  string `json:"behavior"`
	Habitat   string `json:"habitat"`
	CreatedAt string `json:"created_at"`
}

type SpeciesCount struct {
	Species     string `json:"species"`
	TotalCount  int    `json:"total_count"`
	SightingNum int    `json:"sighting_num"`
}

type LocationCount struct {
	Location string `json:"location"`
	Count    int    `json:"count"`
}

func ValidateBehavior(behavior string) error {
	if !validBehaviors[behavior] {
		var valid []string
		for b := range validBehaviors {
			valid = append(valid, b)
		}
		return fmt.Errorf("无效的行为: %s，必须是: %s", behavior, strings.Join(valid, "/"))
	}
	return nil
}

func ValidateHabitat(habitat string) error {
	if !validHabitats[habitat] {
		var valid []string
		for h := range validHabitats {
			valid = append(valid, h)
		}
		return fmt.Errorf("无效的栖息地: %s，必须是: %s", habitat, strings.Join(valid, "/"))
	}
	return nil
}

func ValidateDate(date string) error {
	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return errors.New("日期格式无效，请使用 YYYY-MM-DD 格式")
	}
	return nil
}

func ValidateCount(count int) error {
	if count <= 0 {
		return errors.New("数量必须大于0")
	}
	return nil
}

func (s *Sighting) Validate() error {
	if strings.TrimSpace(s.Species) == "" {
		return errors.New("鸟种名称不能为空")
	}
	if strings.TrimSpace(s.Location) == "" {
		return errors.New("地点不能为空")
	}
	if err := ValidateDate(s.Date); err != nil {
		return err
	}
	if err := ValidateCount(s.Count); err != nil {
		return err
	}
	if err := ValidateBehavior(s.Behavior); err != nil {
		return err
	}
	if err := ValidateHabitat(s.Habitat); err != nil {
		return err
	}
	return nil
}
