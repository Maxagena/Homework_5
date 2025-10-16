package daysteps

import (
	"errors"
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
	parse := strings.Split(datastring, ",")
	if len(parse) != 2 {
		return errors.New("data entered incorrectly")
	}
	step, err := strconv.Atoi(parse[0])
	if err != nil {
		return errors.New("it is not a number")
	}
	if step <= 0 {
		return errors.New("steps less than zero")
	}
	ds.Steps = step
	time, err := time.ParseDuration(parse[1])
	if err != nil {
		return errors.New("wrong time")
	}
	if time <= 0 {
		return errors.New("duration less than zero")
	}
	ds.Duration = time
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", errors.New("error in ActionInfo()")
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)
	return result, nil
}

