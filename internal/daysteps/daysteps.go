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
    Steps int
    Duration time.Duration
    personaldata.Personal
}

func (ds *DaySteps) Parse(s string) error {
    parts := strings.Split(s, ",")
    if len(parts) != 2 { return fmt.Errorf("неверный формат прогулки") }
    steps, err := strconv.Atoi(parts[0])
    if err != nil { return err }
    if steps <= 0 { return fmt.Errorf("некорректные шаги") }
    duration, err := time.ParseDuration(parts[1])
    if err != nil { return err }
    if duration <= 0 { return fmt.Errorf("некорректная длительность") }
    ds.Steps = steps
    ds.Duration = duration
    return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
    calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
    if err != nil { return "", err }
    return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, spentenergy.Distance(ds.Steps, ds.Height), calories), nil
}
