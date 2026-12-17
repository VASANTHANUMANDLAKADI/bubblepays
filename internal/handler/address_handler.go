package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vasanth/bubblepays/internal/model"
	"github.com/vasanth/bubblepays/internal/repository"
)

type AddressHandler struct {
	repo *repository.AddressRepository
}

func NewAddressHandler(repo *repository.AddressRepository) *AddressHandler {
	return &AddressHandler{
		repo: repo,
	}
}

func (h *AddressHandler) CreateAddress(w http.ResponseWriter, r *http.Request) {

	var address model.Address

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	err := json.NewDecoder(r.Body).Decode(&address)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	address.Street = strings.TrimSpace(address.Street)
	address.City = strings.TrimSpace(address.City)
	address.State = strings.TrimSpace(address.State)
	address.PostalCode = strings.TrimSpace(address.PostalCode)

	if address.UserID <= 0 {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if address.Street == "" || address.City == "" || address.State == "" || address.PostalCode == "" {
		http.Error(w, "All address fields are required", http.StatusBadRequest)
		return
	}

	err = h.repo.CreateAddress(r.Context(), &address)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23503" {
				http.Error(w, "User does not exist", http.StatusBadRequest)
				return
			}
		}

		http.Error(w, "Failed to create address", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(address)
}

func (h *AddressHandler) GetAddresses(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	addresses, err := h.repo.GetAddresses(r.Context())
	if err != nil {
		http.Error(w, "Failed to retrieve addresses", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(addresses)
}

func (h *AddressHandler) GetAddressByID(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid address ID", http.StatusBadRequest)
		return
	}

	address, err := h.repo.GetAddressByID(r.Context(), id)
	if err != nil {
		http.Error(w, "Address not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(address)
}

func (h *AddressHandler) UpdateAddress(w http.ResponseWriter, r *http.Request) {

	var address model.Address

	if r.Method != http.MethodPut {
		w.Header().Set("Allow", http.MethodPut)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid address ID", http.StatusBadRequest)
		return
	}

	err = json.NewDecoder(r.Body).Decode(&address)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	address.ID = id
	address.Street = strings.TrimSpace(address.Street)
	address.City = strings.TrimSpace(address.City)
	address.State = strings.TrimSpace(address.State)
	address.PostalCode = strings.TrimSpace(address.PostalCode)

	if address.UserID <= 0 {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if address.Street == "" || address.City == "" || address.State == "" || address.PostalCode == "" {
		http.Error(w, "All address fields are required", http.StatusBadRequest)
		return
	}

	err = h.repo.UpdateAddress(r.Context(), &address)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23503" {
				http.Error(w, "User does not exist", http.StatusBadRequest)
				return
			}
		}

		http.Error(w, "Address not found or update failed", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(address)
}

func (h *AddressHandler) DeleteAddress(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodDelete {
		w.Header().Set("Allow", http.MethodDelete)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid address ID", http.StatusBadRequest)
		return
	}

	err = h.repo.DeleteAddress(r.Context(), id)
	if err != nil {
		http.Error(w, "Address not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
