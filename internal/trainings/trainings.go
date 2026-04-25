package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {

	parts := strings.Split(datastring, ",")

	if len(parts) != 3 {
		return errors.New("неверный формат данных: ожидается 3 значения — количество шагов, вид и продолжительность активности")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("некорректное количество шагов: %w", err)
	}

	if steps <= 0 {
		return errors.New("количество шагов должно быть больше 0")
	}

	t.Steps = steps

	t.TrainingType = parts[1]

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("ошибка парсинга длительности: %w", err)
	}

	if duration <= 0 {
		return errors.New("продолжительность должна быть больше 0")
	}

	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {

	distance := spentenergy.Distance(t.Steps, t.Height)

	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	durationInHours := t.Duration.Hours()

	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("ошибка расчёта калорий для бега: %w", err)
		}
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("ошибка расчёта калорий для ходьбы: %w", err)
		}
	default:
		return "", fmt.Errorf("некорректный тип тренировки: %s", t.TrainingType)
	}

	result := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		t.TrainingType,
		durationInHours,
		distance,
		speed,
		calories,
	)

	return result, nil
}
