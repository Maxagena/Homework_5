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
	parse := strings.Split(datastring, ",")
	if len(parse) != 3 {
		return errors.New("data entered incorrectly")
	}
	steps, err := strconv.Atoi(parse[0])
	if err != nil {
		return errors.New("it is not a number")
	}
	if steps <= 0 {
		return errors.New("steps less than zero")
	}
	t.Steps = steps
	switch parse[1] {
	case "Ходьба":
		t.TrainingType = string(parse[1])
	case "Бег":
		t.TrainingType = string(parse[1])
	}
	time, err := time.ParseDuration(parse[2])
	if err != nil {
		return errors.New("wrong time")
	}
	if time <= 0 {
		return errors.New("duration less than zero")
	}
	t.Duration = time
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	if distance <= 0 {
		return "", errors.New("distance less than zero")
	}
	meenSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if meenSpeed <= 0.0 {
		return "", errors.New("error in spentenergy.MeanSpeed")
	}
	var calories float64
	switch t.TrainingType {
	case "Ходьба":
		calories, _ = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Бег":
		calories, _ = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meenSpeed, calories)
	return result, nil
}
