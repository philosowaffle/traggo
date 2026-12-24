package time

import (
	"testing"

	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/stretchr/testify/assert"
)

func TestInterval(t *testing.T) {
	for _, inter := range []model.Interval{
		model.IntervalSingle, model.IntervalHourly, model.IntervalDaily, model.IntervalWeekly, model.IntervalMonthly, model.IntervalYearly,
	} {
		assert.Equal(t, inter, InternalInterval(ExternalInterval(inter)))
	}
	assert.Panics(t, func() {
		InternalInterval(gqlmodel.StatsInterval("meh"))
	})
	assert.Panics(t, func() {
		ExternalInterval(model.Interval("meh"))
	})
}
