package grate

import (
	"errors"
	"sort"
	"time"
)

type ProfilePoint struct {
	After time.Duration `json:"after"`
	Speed float64       `json:"speed"`
}

type LoadProfile struct {
	Name   string         `json:"name"`
	Points []ProfilePoint `json:"points"`
}

func NewLoadProfile(name string, points []ProfilePoint) (LoadProfile, error) {
	if name == "" || len(points) == 0 {
		return LoadProfile{}, errors.New("load profile is incomplete")
	}
	copyPoints := append([]ProfilePoint(nil), points...)
	sort.Slice(copyPoints, func(i, j int) bool { return copyPoints[i].After < copyPoints[j].After })
	for _, point := range copyPoints {
		if point.After < 0 || point.Speed < 0 || point.Speed > 100 {
			return LoadProfile{}, errors.New("load profile point is outside bounds")
		}
	}
	return LoadProfile{Name: name, Points: copyPoints}, nil
}

func (p LoadProfile) Target(elapsed time.Duration) float64 {
	target := p.Points[0].Speed
	for _, point := range p.Points {
		if elapsed < point.After {
			break
		}
		target = point.Speed
	}
	return target
}

func DefaultStartupProfile() LoadProfile {
	profile, err := NewLoadProfile("startup", []ProfilePoint{
		{After: 0, Speed: 8},
		{After: 2 * time.Minute, Speed: 18},
		{After: 5 * time.Minute, Speed: 32},
		{After: 10 * time.Minute, Speed: 48},
	})
	if err != nil {
		panic(err)
	}
	return profile
}

func DefaultDerateProfile() LoadProfile {
	profile, err := NewLoadProfile("derate", []ProfilePoint{
		{After: 0, Speed: 28},
		{After: time.Minute, Speed: 20},
		{After: 3 * time.Minute, Speed: 12},
	})
	if err != nil {
		panic(err)
	}
	return profile
}
