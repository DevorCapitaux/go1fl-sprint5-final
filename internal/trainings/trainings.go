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

const (
	running = "Бег"
	walking = "Ходьба"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration

	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	values := strings.Split(datastring, ",")
	if len(values) != 3 {
		return fmt.Errorf("trainings: ожидалось 3 значения, получено %d в строке %q", len(values), datastring)
	}

	steps, err := strconv.Atoi(values[0])
	if err != nil {
		return fmt.Errorf("trainings: некорректное количество шагов %q: %w", values[0], err)
	}
	if steps <= 0 {
		return fmt.Errorf("trainings: количество шагов должно быть положительным, получено %d", steps)
	}

	duration, err := time.ParseDuration(values[2])
	if err != nil {
		return fmt.Errorf("trainings: некорректная продолжительность %q: %w", values[2], err)
	}
	if duration <= 0 {
		return fmt.Errorf("trainings: продолжительность должна быть положительной, получено %v", duration)
	}

	t.Steps = steps
	t.TrainingType = values[1]
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	var (
		calories float64
		err      error
	)

	switch t.TrainingType {
	case running:
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case walking:
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("trainings: неизвестный тип тренировки")
	}
	if err != nil {
		return "", fmt.Errorf("trainings: не удалось рассчитать калории: %w", err)
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	info := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, speed, calories,
	)

	return info, nil
}
