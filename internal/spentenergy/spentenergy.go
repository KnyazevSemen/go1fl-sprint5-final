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

	if steps < 0 {
		return 0, errors.New("количество шагов не может быть отрицательным")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть положительным числом")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть положительным числом")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность активности должна быть положительным числом")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	if meanSpeed == 0 {
		return 0, errors.New("не удалось рассчитать среднюю скорость")
	}

	durationInMin := duration.Minutes()

	baseCalories := (weight * meanSpeed * durationInMin) / minInH

	calories := baseCalories * walkingCaloriesCoefficient

	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps < 0 {
		return 0, errors.New("количество шагов не может быть отрицательным")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть положительным чилом")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть положительным числом")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность активности должна быть положительным числом")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	if meanSpeed == 0 {
		return 0, errors.New("не удалось рассчитать среднюю скорость")
	}

	durationInMin := duration.Minutes()

	calories := (weight * meanSpeed * durationInMin) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= 0 {
		return 0
	}

	if steps < 0 {
		return 0
	}

	distance := Distance(steps, height)

	durationInHours := duration.Hours()

	speed := distance / durationInHours

	return speed
}

func Distance(steps int, height float64) float64 {

	stepLength := height * stepLengthCoefficient

	distanceInMeters := float64(steps) * stepLength

	distanceInKm := distanceInMeters / mInKm

	return distanceInKm
}
