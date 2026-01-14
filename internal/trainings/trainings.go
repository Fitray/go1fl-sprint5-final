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
	slice := strings.Split(datastring, ",")
	if len(slice) != 3 {
		return errors.New("Incorrect string data input!")
	}

	steps, err := strconv.Atoi(slice[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("Steps amount can't be less than 0")
	}

	dur, err := time.ParseDuration(slice[2])
	if err != nil {
		return err
	}
	if dur <= 0 {
		return errors.New("Duration can't be less than 0")
	}

	t.Steps = steps
	t.TrainingType = slice[1]
	t.Duration = dur

	return nil
}

func (t Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, t.Height)
	mean := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var (
		cal float64
		err error
	)
	switch t.TrainingType {
	case "Бег":
		cal, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		cal, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		err = errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, t.TrainingType, t.Duration.Hours(), dist, mean, cal), nil
}
