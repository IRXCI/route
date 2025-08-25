package service

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	pvzmodel "gitlab.ozon.dev/r_lion_martinov/homework/internal/domain/pvz_model"
	"gitlab.ozon.dev/r_lion_martinov/homework/internal/utils"
)

func CreateEvent(eventType string, orderID int,
	userID int, status string, actorType string) *pvzmodel.Event {
	event := &pvzmodel.Event{
		EventID:   uuid.New().String(),
		EventType: eventType,
		Timestamp: time.Now().UTC(),
		Source:    utils.KafkaSource,
	}
	event.Actor.Type = actorType
	event.Actor.ID = userID
	event.Order.ID = orderID
	event.Order.UserID = fmt.Sprintf("%d", userID)
	event.Order.Status = status
	return event
}

func CreateEventForMethod(method string,
	orderID int, userID int, action string) *pvzmodel.Event {
	switch method {
	case utils.MethodAccept:
		return CreateEvent(utils.KafkaAcceptOrder,
			orderID, userID, utils.StatusExpects, utils.ActorCourier)
	case utils.MethodReturn:
		return CreateEvent(utils.KafkaReturnToCourier,
			orderID, userID, utils.StatusDeleted, utils.ActorCourier)
	case utils.MethodProcess:
		switch action {
		case utils.ActionIssue:
			return CreateEvent(utils.KafkaIssueOrder,
				orderID, userID, utils.StatusAccepted, utils.ActorClient)
		case utils.ActionReturn:
			return CreateEvent(utils.KafkaReturnByClient,
				orderID, userID, utils.StatusReturned, utils.ActorClient)
		default:
			return nil
		}
	default:
		return nil
	}
}
