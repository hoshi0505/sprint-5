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

var (
	errCountSteps             = errors.New("the number of steps must be greater than 0")
	errWeightMustBePositive   = errors.New("the weight must be positive")
	errHeightMustBePositive   = errors.New("the height must be positive")
	errDurationMustBePositive = errors.New("the duration must be positive")
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errCountSteps
	}

	if weight <= 0 {
		return 0, errWeightMustBePositive
	}

	if height <= 0 {
		return 0, errHeightMustBePositive
	}

	if duration <= 0 {
		return 0, errDurationMustBePositive
	}

	averageSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	quantityCalories := (weight * averageSpeed * durationInMinutes) / minInH

	return quantityCalories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errCountSteps
	}

	if weight <= 0 {
		return 0, errWeightMustBePositive
	}

	if height <= 0 {
		return 0, errHeightMustBePositive
	}

	if duration <= 0 {
		return 0, errDurationMustBePositive
	}

	averageSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * averageSpeed * durationInMinutes) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)

	return distance / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	lenStep := height * stepLengthCoefficient

	return lenStep * float64(steps) / mInKm
}
