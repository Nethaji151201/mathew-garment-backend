package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"mathew_garments_backend/config"
	"mathew_garments_backend/models"
	"mathew_garments_backend/utils"
)

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Phone    string `json:"phone"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Register(w http.ResponseWriter, r *http.Request) {
	log := new(utils.Logger)
	log.SetSid(r)
	log.Log(utils.INFO, "Register (+)")

	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Credentials", "true")
	(w).Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	(w).Header().Set("Access-Control-Allow-Headers", "Accept,Content-Type,Content-Length,Accept-Encoding,X-CSRF-Token,Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var lRespRec models.ApiResponse
	var lReqRec RegisterRequest
	lRespRec.Status = "S"

	if lErrDec := json.NewDecoder(r.Body).Decode(&lReqRec); lErrDec != nil {
		lRespRec.Status = "E"
		lRespRec.ErrMsg = "AuthHandler - 001 Invalid input"
		log.Log(utils.ERROR, "AuthHandler - 001 Invalid input")
		goto marshal
	}

	if lErrReg := processRegister(lReqRec); lErrReg != nil {
		lRespRec.Status = "E"
		lRespRec.ErrMsg = "AuthHandler - 002 " + lErrReg.Error()
		log.Log(utils.ERROR, "AuthHandler - 002 " + lErrReg.Error())
		goto marshal
	}

	lRespRec.Data = map[string]string{"message": "User registered successfully"}

marshal:
	lData, lErr := json.Marshal(lRespRec)
	if lErr != nil {
		fmt.Fprintf(w, "Error taking data"+lErr.Error())
	} else {
		fmt.Fprintf(w, string(lData))
	}
	log.Log(utils.INFO, "Register (-)")
}

func processRegister(lReqRec RegisterRequest) error {
	lHashedPassword, _ := utils.HashPassword(lReqRec.Password)

	lUser := models.User{
		Name:         lReqRec.Name,
		Email:        lReqRec.Email,
		PasswordHash: lHashedPassword,
		Phone:        lReqRec.Phone,
		CreatedBy:    "System",
	}

	lResult := config.GDB.Create(&lUser)
	if lResult.Error != nil {
		return fmt.Errorf("error creating user: %v", lResult.Error)
	}
	return nil
}

func Login(w http.ResponseWriter, r *http.Request) {
	log := new(utils.Logger)
	log.SetSid(r)
	log.Log(utils.INFO, "Login (+)")

	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Credentials", "true")
	(w).Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	(w).Header().Set("Access-Control-Allow-Headers", "Accept,Content-Type,Content-Length,Accept-Encoding,X-CSRF-Token,Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var lRespRec models.ApiResponse
	var lReqRec LoginRequest
	var lToken string
	var lUser models.User
	var lErrLog error
	lRespRec.Status = "S"

	if lErrDec := json.NewDecoder(r.Body).Decode(&lReqRec); lErrDec != nil {
		lRespRec.Status = "E"
		lRespRec.ErrMsg = "AuthHandler - 003 Invalid input"
		log.Log(utils.ERROR, "AuthHandler - 003 Invalid input")
		goto marshal
	}

	lToken, lUser, lErrLog = processLogin(lReqRec, r.RemoteAddr, r.UserAgent())
	if lErrLog != nil {
		lRespRec.Status = "E"
		lRespRec.ErrMsg = "AuthHandler - 004 " + lErrLog.Error()
		log.Log(utils.ERROR, "AuthHandler - 004 " + lErrLog.Error())
		goto marshal
	}

	lRespRec.Data = map[string]interface{}{
		"token": lToken,
		"user":  lUser,
	}

marshal:
	lData, lErr := json.Marshal(lRespRec)
	if lErr != nil {
		fmt.Fprintf(w, "Error taking data"+lErr.Error())
	} else {
		fmt.Fprintf(w, string(lData))
	}
	log.Log(utils.INFO, "Login (-)")
}

func processLogin(lReqRec LoginRequest, pIpAddress string, pUserAgent string) (string, models.User, error) {
	var lUser models.User
	lResult := config.GDB.Where("Email = ?", lReqRec.Email).First(&lUser)
	
	if lResult.Error != nil || !utils.CheckPassword(lReqRec.Password, lUser.PasswordHash) {
		return "", lUser, fmt.Errorf("invalid credentials")
	}

	lToken, lErr := utils.GenerateJWT(lUser.Id)
	if lErr != nil {
		return "", lUser, fmt.Errorf("error generating token")
	}

	// Save Login History
	lLoginHistory := models.LoginHistory{
		UserId:     lUser.Id,
		Token:      lToken,
		LoginTime:  time.Now(),
		ExpiryTime: time.Now().Add(12 * time.Hour),
		IpAddress:  pIpAddress,
		UserAgent:  pUserAgent,
		CreatedBy:  "System",
	}
	config.GDB.Create(&lLoginHistory)

	return lToken, lUser, nil
}
