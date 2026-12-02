package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration

	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	values := strings.Split(datastring, ",")
	if len(values) != 2 {
		return fmt.Errorf("daysteps: ожидалось 2 значения, получено %d в строке %q", len(values), datastring)
	}

	steps, err := strconv.Atoi(values[0])
	if err != nil {
		return fmt.Errorf("daysteps: некорректное количество шагов %q: %w", values[0], err)
	}
	if steps <= 0 {
		return fmt.Errorf("daysteps: количество шагов должно быть положительным, получено %d", steps)
	}

	duration, err := time.ParseDuration(values[1])
	if err != nil {
		return fmt.Errorf("daysteps: некорректная продолжительность %q: %w", values[1], err)
	}
	if duration <= 0 {
		return fmt.Errorf("daysteps: продолжительность должна быть положительной, получено %v", duration)
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("daysteps: не удалось рассчитать калории: %w", err)
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)

	info := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories,
	)

	return info, nil
}
