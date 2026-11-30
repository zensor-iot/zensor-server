package usecases_test

import (
	"time"

	maintenanceDomain "zensor-server/internal/maintenance/domain"

	. "github.com/onsi/ginkgo/v2"
)

var schedulerWorkerTestSchedule = maintenanceDomain.Schedule{
	StartDate: time.Now().AddDate(0, 0, 1),
	Every:     1,
	Unit:      maintenanceDomain.RecurrenceUnitMonth,
}

var _ = Describe("ExecutionWorker", func() {
	Context("scheduleExecutions with the scheduler worker schedule", func() {
		describeExecutionWorkerScheduleExecutions(schedulerWorkerTestSchedule)
	})
})
