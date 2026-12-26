package routes

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/dgyurics/marketly/services"
	"github.com/dgyurics/marketly/types"
	u "github.com/dgyurics/marketly/utilities"
)

type NotificationRoutes struct {
	router
	notificationStore services.NotificationStore
}

func NewNotificationRoutes(notificationStore services.NotificationStore, router router) *NotificationRoutes {
	return &NotificationRoutes{
		router:            router,
		notificationStore: notificationStore,
	}
}

func (h *NotificationRoutes) CreateNotification(w http.ResponseWriter, r *http.Request) {
	var notification types.Notification
	if err := json.NewDecoder(r.Body).Decode(&notification); err != nil {
		u.RespondWithError(w, r, http.StatusBadRequest, "error decoding request payload")
		return
	}

	if notification.Type == "" {
		u.RespondWithError(w, r, http.StatusBadRequest, "type required")
		return
	}
	if notification.Subject == "" {
		u.RespondWithError(w, r, http.StatusBadRequest, "subject required")
		return
	}
	if notification.RecipientID == "" {
		u.RespondWithError(w, r, http.StatusBadRequest, "recipient required")
		return
	}

	if err := h.notificationStore.CreateNotification(r.Context(), &notification); err != nil {
		u.RespondWithError(w, r, http.StatusInternalServerError, err.Error())
		return
	}

	u.RespondWithJSON(w, http.StatusCreated, notification)
}

func (h *NotificationRoutes) GetNotifications(w http.ResponseWriter, r *http.Request) {
	notifications, err := h.notificationStore.GetNotifications(r.Context())
	if err != nil {
		u.RespondWithError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	u.RespondWithJSON(w, http.StatusOK, notifications)
}

func (h *NotificationRoutes) GetNotificationAdmin(w http.ResponseWriter, r *http.Request) {
	notification, err := h.notificationStore.GetNotificationByID(r.Context(), r.PathValue("id"))
	if errors.Is(err, types.ErrNotFound) {
		u.RespondWithError(w, r, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		u.RespondWithError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	u.RespondWithJSON(w, http.StatusOK, notification)
}

func (h *NotificationRoutes) RemoveNotification(w http.ResponseWriter, r *http.Request) {
	notificationID := r.PathValue("id")
	err := h.notificationStore.RemoveNotification(r.Context(), notificationID)
	if errors.Is(err, types.ErrNotFound) {
		u.RespondWithError(w, r, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		u.RespondWithError(w, r, http.StatusInternalServerError, err.Error())
		return
	}

	u.RespondSuccess(w)
}

func (h *NotificationRoutes) GetNotification(w http.ResponseWriter, r *http.Request) {
	notification, err := h.notificationStore.GetNotificationByIDAndUser(r.Context(), r.PathValue("id"))
	if errors.Is(err, types.ErrNotFound) {
		u.RespondWithError(w, r, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		u.RespondWithError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	u.RespondWithJSON(w, http.StatusOK, notification)
}

func (h *NotificationRoutes) CreateMessage(w http.ResponseWriter, r *http.Request) {
	var message types.Message
	message.NotificationID = r.PathValue("id")

	if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
		u.RespondWithError(w, r, http.StatusBadRequest, "error decoding request payload")
		return
	}

	if message.Body == "" {
		u.RespondWithError(w, r, http.StatusBadRequest, "body required")
		return
	}

	if err := h.notificationStore.CreateMessage(r.Context(), &message); err != nil {
		u.RespondWithError(w, r, http.StatusInternalServerError, err.Error())
		return
	}
}

func (h *NotificationRoutes) RegisterRoutes() {
	h.mux.Handle("POST /notifications", h.secure(types.RoleStaff)(h.CreateNotification))
	h.mux.Handle("GET /notifications/{id}", h.secure(types.RoleGuest)(h.GetNotification))
	h.mux.Handle("DELETE /notifications/{id}", h.secure(types.RoleGuest)(h.RemoveNotification))
	h.mux.Handle("GET /notifications/{id}/admin", h.secure(types.RoleStaff)(h.GetNotificationAdmin))
	h.mux.Handle("POST /notifications/{id}/message", h.secure(types.RoleStaff)(h.CreateMessage))
	h.mux.Handle("GET /notifications", h.secure(types.RoleGuest)(h.GetNotifications))
}
