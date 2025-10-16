package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0.0, errors.New("steps less than zero")
	}
	if duration.Seconds() <= 0 {
		return 0.0, errors.New("duration less than zero")
	}
	if weight <= 0 {
		return 0.0, errors.New("weight less than zero")
	}
	if height <= 0 {
		return 0.0, errors.New("height less than zero")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationInMinutes) / minInH
	return calories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0.0, errors.New("steps less than zero")
	}
	if weight <= 0 {
		return 0.0, errors.New("weight less than zero")
	}
	if height <= 0 {
		return 0.0, errors.New("height less than zero")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	if meanSpeed <= 0 {
		return 0.0, errors.New("meanSpeed less than zero")
	}
	durationInMinutes := duration.Minutes()
	if durationInMinutes <= 0 {
		return 0.0, errors.New("duration less than zero")
	}
	return (weight * meanSpeed * durationInMinutes) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 {
		return 0.0
	}
	if duration.Hours() <= 0 {
		return 0.0
	}
	if height <= 0 {
		return 0.0
	}
	distance := Distance(steps, height)
	meenSpeed := distance / duration.Hours()
	return meenSpeed
}

func Distance(steps int, height float64) float64 {
	lenSteps := height * stepLengthCoefficient
	distance := (float64(steps) * lenSteps) / mInKm
	return distance
}

