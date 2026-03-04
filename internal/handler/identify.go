package handler

import (
	"bitespeed-reconciliation/internal/db"
	"encoding/json"
	"net/http"
)

type IdentifyRequest struct {
	Email       *string `json:"email"`
	PhoneNumber *string `json:"phoneNumber"`
}

type IdentifyResponse struct {
	Contact struct {
		PrimaryContactID    int32    `json:"primaryContactId"`
		Emails              []string `json:"emails"`
		PhoneNumbers        []string `json:"phoneNumbers"`
		SecondaryContactIDs []int32  `json:"secondaryContactIds"`
	} `json:"contact"`
}

func Identify(q *db.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req IdentifyRequest
		json.NewDecoder(r.Body).Decode(&req)

		if req.Email == nil && req.PhoneNumber == nil {
			http.Error(w, "email or phone required", 400)
			return
		}

		ctx := r.Context()

		contacts, _ := q.GetContactsByEmailOrPhone(ctx,
			db.GetContactsByEmailOrPhoneParams{
				Email:       req.Email,
				PhoneNumber: req.PhoneNumber,
			})

		// If no contacts exist
		if len(contacts) == 0 {
			newContact, _ := q.CreateContact(ctx,
				db.CreateContactParams{
					PhoneNumber:    req.PhoneNumber,
					Email:          req.Email,
					LinkedID:       nil,
					LinkPrecedence: "primary",
				})

			var resp IdentifyResponse
			resp.Contact.PrimaryContactID = newContact.ID
			if newContact.Email != nil {
				resp.Contact.Emails = []string{*newContact.Email}
			}
			if newContact.PhoneNumber != nil {
				resp.Contact.PhoneNumbers = []string{*newContact.PhoneNumber}
			}

			json.NewEncoder(w).Encode(resp)
			return
		}
		// merge logic
		w.Write([]byte("merge logic"))
	}
}
