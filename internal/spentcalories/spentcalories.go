package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// Кастомные ошибки
var (
	ErrStepsMustBePositive    = fmt.Errorf("количество шагов должно быть положительным")
	ErrDurationMustBePositive = fmt.Errorf("продолжительность должна быть положительной")
	ErrWeightHeightPositive   = fmt.Errorf("вес и рост должны быть положительными")
	ErrInvalidFormat          = fmt.Errorf("неверный формат данных")
	ErrIvalidTrainingType     = fmt.Errorf("неизвестный тип тренировки")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	dataSlice := strings.Split(data, ",")
	if len(dataSlice) != 3 {
		return 0, "", 0, ErrInvalidFormat
	}

	steps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		log.Println(err)
		return 0, "", 0, err
	}
	if steps <= 0 {
		log.Println(ErrStepsMustBePositive)
		return 0, "", 0, ErrStepsMustBePositive
	}

	activity := dataSlice[1]

	duration, err := time.ParseDuration(dataSlice[2])
	if err != nil {
		log.Println(err)
		return 0, "", 0, err
	}
	if duration <= 0 {
		log.Println(ErrDurationMustBePositive)
		return 0, "", 0, ErrDurationMustBePositive
	}
	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return (float64(steps) * stepLength) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 {
		log.Println(ErrStepsMustBePositive)
		return 0
	}
	if duration <= 0 {
		log.Println(ErrDurationMustBePositive)
		return 0
	}
	if height <= 0 {
		log.Println(ErrWeightHeightPositive)
		return 0
	}
	return distance(steps, height) / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	var calories float64

	if height <= 0 || weight <= 0 {
		log.Println(ErrWeightHeightPositive)
		return "", ErrWeightHeightPositive
	}

	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	switch activity {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		return "", ErrIvalidTrainingType
	}
	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity, duration.Hours(), distance(steps, height), meanSpeed(steps, height, duration), calories,
	), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, ErrStepsMustBePositive
	}
	if duration <= 0 {
		return 0, ErrDurationMustBePositive
	}
	if weight <= 0 || height <= 0 {
		return 0, ErrWeightHeightPositive
	}
	speed := meanSpeed(steps, height, duration)
	return (weight * speed * duration.Minutes()) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, ErrStepsMustBePositive
	}
	if duration <= 0 {
		return 0, ErrDurationMustBePositive
	}
	if weight <= 0 || height <= 0 {
		return 0, ErrWeightHeightPositive
	}
	speed := meanSpeed(steps, height, duration)
	calories := (weight * speed * duration.Minutes()) / minInH
	return calories * walkingCaloriesCoefficient, nil
}
