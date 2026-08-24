package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"prod/internal/models"
	"prod/internal/service"
)
type Handler struct {
	Store   *service.DataStore
	BaseURL string
}

func NewHandler(store *service.DataStore, baseURL string) *Handler {
	return &Handler{
		Store: store,
		BaseURL: baseURL,
	}
}




func ResponseJson(w http.ResponseWriter, statuscode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(payload)
}

func ResponseError(w http.ResponseWriter, statuscode int, message string) {
	ResponseJson(w, statuscode, models.ErrorResponse{Error: message})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		ResponseError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	req := models.RegLogin{}

	err := json.NewDecoder(r.Body).Decode(&req); if err != nil{
		ResponseError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.Store.Register(r.Context(), req.Email, req.Password); if err != nil{
		ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}
	ResponseJson(w, http.StatusOK,models.RegRes{
		Id: id,
		Email: req.Email,
	})
}


func (h *Handler) Login(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		ResponseError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	req := models.RegLogin{}

	err := json.NewDecoder(r.Body).Decode(&req); if err != nil{
		ResponseError(w, http.StatusBadRequest, err.Error())
		return
	}

	token, err := h.Store.Login(r.Context(), req.Email, req.Password)
	if err != nil{
		ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}
	ResponseJson(w, http.StatusOK, models.LogRes{
		Token: token,
	})
}

const userContextKey = "userID"

func (h *Handler) Test(w http.ResponseWriter, r *http.Request){
	// Извлекаем данные из контекста запроса
	ctxUser := r.Context().Value("data").(*models.AppClaims)


	id := ctxUser.UserID
	// log.Println(id)
	ResponseJson(w, http.StatusOK, map[string]string{"message":"hello", "your ID": string(id)})
}



func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		ResponseError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	ctxUser := r.Context().Value("data").(*models.AppClaims)
	id := ctxUser.UserID

	req := models.Taskreq{}
	err := json.NewDecoder(r.Body).Decode(&req); if err != nil{
		ResponseError(w, http.StatusBadRequest, err.Error())
		return
	}
	model, err := h.Store.CreateTask(r.Context(), id, req.Title, string(req.Description))
	if err != nil{
		ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}

	ResponseJson(w, http.StatusCreated, model)
}


func (h *Handler) GetAllTask(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodGet{
		ResponseError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	ctxUser := r.Context().Value("data").(*models.AppClaims)
	id := ctxUser.UserID

	tasks, err := h.Store.GetallTask(r.Context(), id)
	if err != nil{
		ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}

	ResponseJson(w, http.StatusOK, models.TaskListe{Items: tasks})
}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPut{
		ResponseError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	ctxUser := r.Context().Value("data").(*models.AppClaims)
	id := r.PathValue("id")
	user_id := ctxUser.UserID
	req := models.Taskreq{}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil{
		ResponseError(w, http.StatusBadRequest, err.Error())
		return
	}
	num, err := strconv.Atoi(id)
	if err != nil{
		ResponseError(w, http.StatusBadRequest, err.Error())
		return
	}
	task, err := h.Store.UpdateTask(r.Context(), user_id, num, string(req.Status), req.Title,string(req.Description))
	if err != nil{
		ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}
	ResponseJson(w, http.StatusOK, task)
}


func (h *Handler) DaleteTask(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodDelete{
		ResponseError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	ctxUser := r.Context().Value("data").(*models.AppClaims)
	id := r.PathValue("id")
	user_id := ctxUser.UserID
	num, err := strconv.Atoi(id)
	if err != nil{
		ResponseError(w, http.StatusBadRequest, err.Error())
		return
	}
	err = h.Store.DeleteTask(r.Context(), user_id, num)
	if err != nil{
		ResponseError(w, http.StatusInternalServerError, err.Error())
		return
	}
	ResponseJson(w, http.StatusNoContent, map[string]string{"message":"Deleted"})
}