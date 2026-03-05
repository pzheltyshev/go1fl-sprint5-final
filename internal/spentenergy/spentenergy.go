package spentenergy

import (
	"errors"
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

var errorWrongInputData = errors.New("Wrong input data")

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errorWrongInputData
	}

	speed := MeanSpeed(steps, height, duration)

	durationMin := duration.Minutes()

	ccal := (weight * speed * durationMin) / float64(minInH)

	return ccal * walkingCaloriesCoefficient, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errorWrongInputData
	}

	speed := MeanSpeed(steps, height, duration)

	durationMin := duration.Minutes()

	ccal := (weight * speed * durationMin) / float64(minInH)

	return ccal, nil

}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if steps <= 0 || height <= 0 || duration <= 0 {
		fmt.Println(errorWrongInputData)
		return 0
	}

	dist := Distance(steps, height)

	if dist == 0 {
		fmt.Println(errorWrongInputData)
		return 0
	}

	return dist / duration.Hours()

}

func Distance(steps int, height float64) float64 {

	if steps <= 0 || height <= 0 {
		fmt.Println(errorWrongInputData)
		return 0
	}

	stepLenght := height * stepLengthCoefficient

	return stepLenght * float64(steps) / float64(mInKm)
}
