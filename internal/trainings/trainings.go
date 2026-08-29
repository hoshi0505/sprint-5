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

const (
	activityRunning = "Бег"
	activityWalking = "Ходьба"
)

var (
	errCountSteps             = errors.New("the number of steps must be greater than 0")
	errDurationMustBePositive = errors.New("the duration must be positive")
	errEmptyActivityType      = errors.New("empty activity type")
	errActivityType           = errors.New("неизвестный тип тренировки") // текст зафиксирован в ТЗ
	errQuantityActivityData   = errors.New("incorrect number of parameters")
)

func (t *Training) Parse(dataString string) (err error) {
	activityData := strings.Split(dataString, ",")

	if len(activityData) != 3 {
		return errQuantityActivityData
	}

	steps, err := strconv.Atoi(activityData[0])

	if err != nil {
		return err
	}

	if steps <= 0 {
		return errCountSteps
	}

	duration, err := time.ParseDuration(activityData[2])

	if err != nil {
		return err
	}

	if duration <= 0 {
		return errDurationMustBePositive
	}

	if activityData[1] == "" {
		return errEmptyActivityType
	}

	t.Steps = steps
	t.TrainingType = activityData[1]
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	averageSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var (
		calories float64
		err      error
	)

	switch t.TrainingType {
	case activityRunning:
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case activityWalking:
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errActivityType
	}

	if err != nil {
		return "", err
	}

	template := "Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n"

	return fmt.Sprintf(template, t.TrainingType, t.Duration.Hours(), distance, averageSpeed, calories), nil
}
