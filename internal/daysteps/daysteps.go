package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	spentcalories "github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

// Кастомные ошибки
var (
	ErrStepsMustBePositive    = fmt.Errorf("количество шагов должно быть положительным")
	ErrDurationMustBePositive = fmt.Errorf("продолжительность должна быть положительной")
	ErrWeightHeightPositive   = fmt.Errorf("вес и рост должны быть положительными")
	ErrInvalidFormat          = fmt.Errorf("неверный формат данных")
)

func parsePackage(data string) (int, time.Duration, error) {
	dataSlice := strings.Split(data, ",")
	if len(dataSlice) != 2 {
		return 0, 0, ErrInvalidFormat
	}
	steps, err := strconv.Atoi(dataSlice[0])
	// Ошибка конвертации
	if err != nil {
		log.Println(err)
		return 0, 0, err
	}

	duration, err := time.ParseDuration(dataSlice[1])
	// Ошибка парсинга продолжительности
	if err != nil {
		log.Println(err)
		return 0, 0, err
	}
	if steps <= 0 {
		err := ErrStepsMustBePositive
		log.Println(err)
		return 0, 0, err
	}
	if duration <= 0 {
		err := ErrDurationMustBePositive
		log.Println(err)
		return 0, 0, err
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		log.Println(ErrStepsMustBePositive)
		return ""
	}
	if weight <= 0 || height <= 0 {
		log.Println(ErrWeightHeightPositive)
		return ""
	}
	distance := (float64(steps) * stepLength) / float64(mInKm)
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}
	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distance, calories,
	)
}
