package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const dataFile = "sightings.json"

type Storage struct {
	filename string
}

func NewStorage() *Storage {
	return &Storage{filename: dataFile}
}

func (s *Storage) Load() ([]Sighting, error) {
	if _, err := os.Stat(s.filename); os.IsNotExist(err) {
		return []Sighting{}, nil
	}

	data, err := os.ReadFile(s.filename)
	if err != nil {
		return nil, fmt.Errorf("读取数据文件失败: %w", err)
	}

	if len(data) == 0 {
		return []Sighting{}, nil
	}

	var sightings []Sighting
	if err := json.Unmarshal(data, &sightings); err != nil {
		return nil, fmt.Errorf("解析JSON数据失败: %w", err)
	}

	return sightings, nil
}

func (s *Storage) Save(sightings []Sighting) error {
	data, err := json.MarshalIndent(sightings, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化数据失败: %w", err)
	}

	if err := os.WriteFile(s.filename, data, 0644); err != nil {
		return fmt.Errorf("写入数据文件失败: %w", err)
	}

	return nil
}

func (s *Storage) AddSighting(sighting *Sighting) error {
	sightings, err := s.Load()
	if err != nil {
		return err
	}

	newID := 1
	if len(sightings) > 0 {
		newID = sightings[len(sightings)-1].ID + 1
	}

	sighting.ID = newID
	sighting.CreatedAt = time.Now().Format(time.RFC3339)

	sightings = append(sightings, *sighting)

	return s.Save(sightings)
}

func (s *Storage) GetSpeciesList() ([]SpeciesCount, error) {
	sightings, err := s.Load()
	if err != nil {
		return nil, err
	}

	speciesMap := make(map[string]*SpeciesCount)
	for _, sighting := range sightings {
		sc, exists := speciesMap[sighting.Species]
		if !exists {
			sc = &SpeciesCount{Species: sighting.Species}
			speciesMap[sighting.Species] = sc
		}
		sc.TotalCount += sighting.Count
		sc.SightingNum++
	}

	var result []SpeciesCount
	for _, sc := range speciesMap {
		result = append(result, *sc)
	}

	return result, nil
}

func (s *Storage) GetTopLocations(topN int) ([]LocationCount, error) {
	sightings, err := s.Load()
	if err != nil {
		return nil, err
	}

	locationMap := make(map[string]int)
	for _, sighting := range sightings {
		locationMap[sighting.Location]++
	}

	var result []LocationCount
	for location, count := range locationMap {
		result = append(result, LocationCount{Location: location, Count: count})
	}

	for i := 0; i < len(result)-1; i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].Count > result[i].Count {
				result[i], result[j] = result[j], result[i]
			}
		}
	}

	if topN > 0 && topN < len(result) {
		result = result[:topN]
	}

	return result, nil
}

func (s *Storage) GetRareSpecies(threshold int) ([]SpeciesCount, error) {
	speciesList, err := s.GetSpeciesList()
	if err != nil {
		return nil, err
	}

	var rare []SpeciesCount
	for _, sc := range speciesList {
		if sc.SightingNum <= threshold {
			rare = append(rare, sc)
		}
	}

	return rare, nil
}
