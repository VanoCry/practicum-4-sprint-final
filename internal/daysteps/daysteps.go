package daysteps

import (
	"errors"
	"fmt"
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

func parsePackage(data string) (int, time.Duration, error) {
	dataSlice := strings.Split(data, ",")
	if len(dataSlice) != 2 {
		return 0, 0, errors.New("Отсутствуют данные для parsePackage (шаги либо продолжительность)")
	}
	steps, err := strconv.Atoi(dataSlice[0])
	// Ошибка конвертации
	if err != nil {
		return 0, 0, err
	}

	duration, err := time.ParseDuration(dataSlice[1])
	// Ошибка парсинга продолжительности
	if err != nil {
		return 0, 0, err
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		fmt.Errorf("Ошибка parsePackage: %w\n", err)
		return ""
	}
	if steps == 0 {
		return ""
	}
	distance := (float64(steps) * stepLength) / float64(mInKm)
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		fmt.Errorf("Ошибка spentcalories.WalkingSpentCalories: %w\n", err)
		return ""
	}
	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.",
		steps, distance, calories,
	)
}
