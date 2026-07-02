package matchclock

import (
	"fmt"
	"time"

	"footballscore/internal/models"
)

type TimeState struct {
	Minute      int
	ExtraMinute int
	Second      int
	Display     string
}

func Compute(m models.Match, now time.Time) TimeState {
	if m.Status != "live" {
		return TimeState{Display: "00:00"}
	}
	if m.IsOnBreak {
		return formatTime(m.FrozenMinute, m.FrozenExtraMinute, m.FrozenSecond)
	}

	if m.CurrentHalf == 1 && m.StartedAt != nil {
		elapsed := int(now.Sub(*m.StartedAt).Seconds())
		return fromElapsed(elapsed, 1)
	}
	if m.CurrentHalf == 2 && m.SecondHalfStartedAt != nil {
		elapsed := int(now.Sub(*m.SecondHalfStartedAt).Seconds())
		return secondHalfTime(elapsed)
	}
	return TimeState{Display: "00:00"}
}

func secondHalfTime(elapsed int) TimeState {
	if elapsed < 0 {
		elapsed = 0
	}
	minute := 45 + elapsed/60
	second := elapsed % 60
	if minute < 90 {
		return TimeState{
			Minute:  minute,
			Second:  second,
			Display: fmt.Sprintf("%02d:%02d", minute, second),
		}
	}
	extraSeconds := elapsed - 45*60
	return formatTime(90, extraSeconds/60, extraSeconds%60)
}

func fromElapsed(totalSeconds int, half int) TimeState {
	if totalSeconds < 0 {
		totalSeconds = 0
	}
	minute := totalSeconds / 60
	second := totalSeconds % 60

	if half == 1 && totalSeconds > 45*60 {
		extraSeconds := totalSeconds - 45*60
		return formatTime(45, extraSeconds/60, extraSeconds%60)
	}

	return TimeState{
		Minute:  minute,
		Second:  second,
		Display: fmt.Sprintf("%02d:%02d", minute, second),
	}
}

func formatTime(minute, extraMinute, second int) TimeState {
	display := fmt.Sprintf("%02d:%02d", minute, second)
	if extraMinute > 0 || second > 0 {
		if minute >= 45 {
			display = fmt.Sprintf("%d+%d:%02d", minute, extraMinute, second)
		}
	}
	return TimeState{
		Minute:      minute,
		ExtraMinute: extraMinute,
		Second:      second,
		Display:     display,
	}
}

func FormatEventTime(minute, extraMinute, second int) string {
	if extraMinute > 0 || (minute >= 45 && second > 0 && minute < 46) {
		return fmt.Sprintf("%d+%d:%02d", minute, extraMinute, second)
	}
	return fmt.Sprintf("%02d:%02d", minute, second)
}
