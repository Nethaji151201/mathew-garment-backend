package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"mathew_garments_backend/config"
	"mathew_garments_backend/models"
	"mathew_garments_backend/utils"
)

func GetProducts(w http.ResponseWriter, r *http.Request) {
	log := new(utils.Logger)
	log.SetSid(r)
	log.Log(utils.INFO, "GetProducts (+)")

	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Credentials", "true")
	(w).Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	(w).Header().Set("Access-Control-Allow-Headers", "Accept,Content-Type,Content-Length,Accept-Encoding,X-CSRF-Token,Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var lRespRec models.ApiResponse
	lRespRec.Status = "S"

	lProducts, lErrGet := fetchProducts()
	if lErrGet != nil {
		lRespRec.Status = "E"
		lRespRec.ErrMsg = "ProductHandler - 001 " + lErrGet.Error()
		log.Log(utils.ERROR, "ProductHandler - 001 " + lErrGet.Error())
		goto marshal
	}

	lRespRec.Data = lProducts

marshal:
	lData, lErr := json.Marshal(lRespRec)
	if lErr != nil {
		fmt.Fprintf(w, "Error taking data"+lErr.Error())
	} else {
		fmt.Fprintf(w, string(lData))
	}
	log.Log(utils.INFO, "GetProducts (-)")
}

func fetchProducts() ([]models.Product, error) {
	var lProducts []models.Product
	lErr := config.GDB.Preload("Images").Preload("Variants").Preload("Category").Find(&lProducts).Error
	return lProducts, lErr
}

func SearchProducts(w http.ResponseWriter, r *http.Request) {
	log := new(utils.Logger)
	log.SetSid(r)
	log.Log(utils.INFO, "SearchProducts (+)")

	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Credentials", "true")
	(w).Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	(w).Header().Set("Access-Control-Allow-Headers", "Accept,Content-Type,Content-Length,Accept-Encoding,X-CSRF-Token,Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var lRespRec models.ApiResponse
	lRespRec.Status = "S"

	lQuery := r.URL.Query().Get("q")
	
	lProducts, lErrGet := fetchSearchProducts(lQuery)
	if lErrGet != nil {
		lRespRec.Status = "E"
		lRespRec.ErrMsg = "ProductHandler - 002 " + lErrGet.Error()
		log.Log(utils.ERROR, "ProductHandler - 002 " + lErrGet.Error())
		goto marshal
	}

	lRespRec.Data = lProducts

marshal:
	lData, lErr := json.Marshal(lRespRec)
	if lErr != nil {
		fmt.Fprintf(w, "Error taking data"+lErr.Error())
	} else {
		fmt.Fprintf(w, string(lData))
	}
	log.Log(utils.INFO, "SearchProducts (-)")
}

func fetchSearchProducts(lQuery string) ([]models.Product, error) {
	var lProducts []models.Product
	if lQuery == "" {
		return lProducts, nil
	}

	lSearchStr := "%" + strings.ToLower(lQuery) + "%"
	lErr := config.GDB.Preload("Images").Where("LOWER(Name) LIKE ? OR LOWER(Description) LIKE ?", lSearchStr, lSearchStr).Find(&lProducts).Error
	return lProducts, lErr
}

func GetCategories(w http.ResponseWriter, r *http.Request) {
	log := new(utils.Logger)
	log.SetSid(r)
	log.Log(utils.INFO, "GetCategories (+)")

	(w).Header().Set("Access-Control-Allow-Origin", "*")
	(w).Header().Set("Access-Control-Allow-Credentials", "true")
	(w).Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	(w).Header().Set("Access-Control-Allow-Headers", "Accept,Content-Type,Content-Length,Accept-Encoding,X-CSRF-Token,Authorization")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	var lRespRec models.ApiResponse
	lRespRec.Status = "S"

	lCategories, lErrGet := fetchCategories()
	if lErrGet != nil {
		lRespRec.Status = "E"
		lRespRec.ErrMsg = "ProductHandler - 003 " + lErrGet.Error()
		log.Log(utils.ERROR, "ProductHandler - 003 " + lErrGet.Error())
		goto marshal
	}

	lRespRec.Data = lCategories

marshal:
	lData, lErr := json.Marshal(lRespRec)
	if lErr != nil {
		fmt.Fprintf(w, "Error taking data"+lErr.Error())
	} else {
		fmt.Fprintf(w, string(lData))
	}
	log.Log(utils.INFO, "GetCategories (-)")
}

func fetchCategories() ([]models.Category, error) {
	var lCategories []models.Category
	lErr := config.GDB.Find(&lCategories).Error
	return lCategories, lErr
}
