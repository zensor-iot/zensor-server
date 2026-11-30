package domain_test

import (
	"time"
	"zensor-server/internal/infra/utils"

	maintenanceDomain "zensor-server/internal/maintenance/domain"
	shareddomain "zensor-server/internal/shared_kernel/domain"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Execution", func() {
	Context("MarkCompleted", func() {
		var execution maintenanceDomain.Execution

		BeforeEach(func() {
			var err error
			execution, err = maintenanceDomain.NewExecutionBuilder().
				WithActivityID(shareddomain.ID(utils.GenerateUUID())).
				WithScheduledDate(time.Now().AddDate(0, 0, -1)).
				WithFieldValues(map[string]any{"filter_type": "carbon", "notes": "prefilled"}).
				Build()
			Expect(err).NotTo(HaveOccurred())
		})

		When("field values are captured on completion", func() {
			It("should record completion and merge captured values over defaults", func() {
				execution.MarkCompleted("user@example.com", map[string]any{"notes": "replaced", "hours": 2})

				Expect(execution.IsCompleted()).To(BeTrue())
				Expect(string(*execution.CompletedBy)).To(Equal("user@example.com"))
				Expect(execution.FieldValues).To(HaveKeyWithValue("filter_type", "carbon"))
				Expect(execution.FieldValues).To(HaveKeyWithValue("notes", "replaced"))
				Expect(execution.FieldValues).To(HaveKeyWithValue("hours", 2))
			})
		})

		When("no field values are captured", func() {
			It("should keep the existing field values", func() {
				execution.MarkCompleted("user@example.com", nil)

				Expect(execution.IsCompleted()).To(BeTrue())
				Expect(execution.FieldValues).To(HaveKeyWithValue("filter_type", "carbon"))
				Expect(execution.FieldValues).To(HaveKeyWithValue("notes", "prefilled"))
			})
		})

		When("the execution is completed", func() {
			It("should record the completion timestamp", func() {
				before := time.Now().Add(-1 * time.Second)
				execution.MarkCompleted("user@example.com", nil)
				after := time.Now()

				Expect(execution.CompletedAt).NotTo(BeNil())
				Expect(execution.CompletedAt.Time).To(BeTemporally(">=", before))
				Expect(execution.CompletedAt.Time).To(BeTemporally("<=", after))
			})

			It("should reset the overdue days to zero", func() {
				execution.OverdueDays = 5

				execution.MarkCompleted("user@example.com", nil)

				Expect(execution.OverdueDays).To(BeZero())
			})
		})

		When("the execution is completed before its scheduled date", func() {
			It("should record the timestamp and keep the overdue days at zero", func() {
				ahead, err := maintenanceDomain.NewExecutionBuilder().
					WithActivityID(shareddomain.ID(utils.GenerateUUID())).
					WithScheduledDate(time.Now().AddDate(0, 0, 3)).
					WithFieldValues(map[string]any{"notes": "done early"}).
					Build()
				Expect(err).NotTo(HaveOccurred())

				ahead.MarkCompleted("user@example.com", nil)

				Expect(ahead.IsCompleted()).To(BeTrue())
				Expect(ahead.CompletedAt).NotTo(BeNil())
				Expect(ahead.OverdueDays).To(BeZero())
				Expect(ahead.CalculateOverdueDays(time.Now())).To(BeZero())
			})
		})
	})

	Context("NotificationDaysSent", func() {
		var execution maintenanceDomain.Execution

		BeforeEach(func() {
			var err error
			execution, err = maintenanceDomain.NewExecutionBuilder().
				WithActivityID(shareddomain.ID(utils.GenerateUUID())).
				WithScheduledDate(time.Now().AddDate(0, 0, 7)).
				Build()
			Expect(err).NotTo(HaveOccurred())
		})

		When("no notification days have been sent", func() {
			It("should report the day as not sent", func() {
				Expect(execution.HasNotificationDaySent(7)).To(BeFalse())
			})
		})

		When("marking a notification day as sent", func() {
			It("should record the day as sent", func() {
				execution.MarkNotificationDaySent(7)

				Expect(execution.HasNotificationDaySent(7)).To(BeTrue())
			})
		})

		When("marking the same notification day twice", func() {
			It("should not duplicate the day", func() {
				execution.MarkNotificationDaySent(7)
				execution.MarkNotificationDaySent(7)

				Expect(execution.NotificationDaysSent).To(Equal(maintenanceDomain.Days{7}))
			})
		})

		When("marking multiple notification days", func() {
			It("should keep distinct days", func() {
				execution.MarkNotificationDaySent(7)
				execution.MarkNotificationDaySent(1)

				Expect(execution.HasNotificationDaySent(7)).To(BeTrue())
				Expect(execution.HasNotificationDaySent(1)).To(BeTrue())
				Expect(execution.HasNotificationDaySent(2)).To(BeFalse())
			})
		})
	})
})
