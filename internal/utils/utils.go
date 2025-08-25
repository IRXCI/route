package utils

import (
	"fmt"
	"strings"
	"time"

	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	cstmErr "gitlab.ozon.dev/r_lion_martinov/homework/pkg/custom_errors"

	"github.com/spf13/cobra"
)

const (
	StorageFile = "orders.json"

	// получен, ожидает выдачи клиенту
	StatusExpects = "expected"
	// выдан клиенту
	StatusAccepted = "accepted"
	// возвращен клиентом в пвз
	StatusReturned = "returned"
	// возвращен курьеру из пвз
	StatusDeleted = "deleted"

	CanBeReturn = 48 * time.Hour

	UnspecifiedPackage = ""
	BagPackage         = "bag"
	BoxPackage         = "box"
	FilmPackage        = "film"
	BagPlusFilmPackage = "bag+film"
	BoxPlusFilmPackage = "box+film"

	KafkaSource = "pvz-api"
	// Принятие заказа от курьера (POST /orders)
	KafkaAcceptOrder = "order_accepted"
	// Возврат заказа курьеру (DELETE /orders/{order_id})
	KafkaReturnToCourier = "order_returned_to_courier"
	// Выдача заказа клиенту (POST /orders/process)
	KafkaIssueOrder = "order_issued"
	// Принятие возврата от клиента (POST /orders/process)
	KafkaReturnByClient = "order_returned_by_client"

	ActorCourier = "courier"
	ActorClient  = "client"

	MethodAccept  = "accept"
	MethodReturn  = "return"
	MethodProcess = "process"

	NoAction     = ""
	ActionIssue  = "issue"
	ActionReturn = "return"

	// OutboxStatusCreated - запись создана и готова к обработке
	OutboxStatusCreated = "CREATED"
	// OutboxStatusProcessing - запись обрабатывается
	OutboxStatusProcessing = "PROCESSING"
	// OutboxStatusCompleted - запись успешно обработана
	OutboxStatusCompleted = "COMPLETED"
	// OutboxStatusFailed - запись не удалось обработать
	OutboxStatusFailed = "FAILED"

	WorkerOutbox        = "OutboxWorker"
	WorkerOutboxLock    = "OutboxLockWorker"
	WorkerOutboxProcess = "OutboxProcessWorker"
)

func CleanStr(s string) string {
	cleaned := strings.TrimSpace(s)
	cleaned = strings.Trim(cleaned, `"'`)
	return cleaned
}

func ValidateFlags(cmd *cobra.Command, flags []string) error {
	for _, flag := range flags {
		value := cmd.Flag(flag).Value.String()
		trimmed := CleanStr(value)

		if trimmed == "" || trimmed == `""` || trimmed == `''` {
			return cstmErr.ErrValidationFailed
		}

		if strings.HasPrefix(trimmed, "--") {
			return cstmErr.ErrValidationFailed
		}
	}

	for _, flag := range flags {
		if !cmd.Flags().Changed(flag) {
			return cstmErr.ErrValidationFailed
		}
	}

	return nil
}

func ParseDate(dateStr string) (time.Time, error) {
	return time.Parse(time.DateOnly, dateStr)
}

func FormatOrder(order pvzmodel.Order) string {
	return fmt.Sprintf("ORDER: %v %v %s %s %s %.2f %.2f\n",
		order.ID,
		order.UserID,
		order.Status,
		order.ExpiresAt.Format(time.DateOnly),
		order.Package,
		order.Weight,
		order.Price)
}
