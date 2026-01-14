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

func checkVariables(steps int, weight, height float64, duration time.Duration) error {
	var err error
	if steps <= 0 {
		err = errors.New("Steps amount can't be less than 0")
	} else if weight <= 0 {
		err = errors.New("Weight can't be less than 0")
	} else if height <= 0 {
		err = errors.New("Height can't be less than 0")
	} else if duration.Minutes() <= 0 {
		err = errors.New("Duration can't be less than 0")
	}
	return err
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if err := checkVariables(steps, weight, height, duration); err != nil {
		return 0, err
	}

	mean := MeanSpeed(steps, height, duration)
	return duration.Minutes() * weight * mean * walkingCaloriesCoefficient / float64(minInH), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if err := checkVariables(steps, weight, height, duration); err != nil {
		return 0, err
	}

	mean := MeanSpeed(steps, height, duration)
	return weight * mean * duration.Minutes() / float64(minInH), nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0
	}
	dist := Distance(steps, height)
	return dist / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	if steps <= 0 {
		return 0
	}

	return height * stepLengthCoefficient * float64(steps) / float64(mInKm)
}
