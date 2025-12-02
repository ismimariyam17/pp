package handle

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Dzox13524/PA_Funcpro_Kel12/internal/response"
	"github.com/Dzox13524/PA_Funcpro_Kel12/internal/service"
	"gorm.io/gorm"
)

type ProductHandler struct {
	productService service.ProductServiceInterface
}

func NewProductHandler(productService service.ProductServiceInterface) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

func (h *ProductHandler) HandleCreateProduct(w http.ResponseWriter, r *http.Request) {
	var req service.CreateProductRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, "error_bad_request", "Format JSON tidak valid!")
		return
	}

	newProduct, err := h.productService.Create(r.Context(), req)
	if err != nil {
		response.WriteJSON(w, http.StatusInternalServerError, "error_internal", err.Error())
		return
	}
	response.WriteJSON(w, http.StatusCreated, "success_created", newProduct)
}

func (h *ProductHandler) HandleGetAllProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.productService.GetAll(r.Context())
	if err != nil {
		response.WriteJSON(w, http.StatusInternalServerError, "error_internal", err.Error())
		return
	}
	response.WriteJSON(w, http.StatusOK, "success", products)
}

func (h *ProductHandler) HandleGetProductByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.WriteJSON(w, http.StatusBadRequest, "error_bad_request", "ID Produk diperlukan")
		return
	}

	product, err := h.productService.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || product.ID == "" {
			response.WriteJSON(w, http.StatusNotFound, "error_not_found", "Produk tidak ditemukan")
		} else {
			response.WriteJSON(w, http.StatusInternalServerError, "error_internal", err.Error())
		}
		return
	}
	response.WriteJSON(w, http.StatusOK, "success", product)
}

func (h *ProductHandler) HandleUpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.WriteJSON(w, http.StatusBadRequest, "error_bad_request", "ID Produk diperlukan")
		return
	}

	var req service.UpdateProductRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, "error_bad_request", "Format JSON tidak valid!")
		return
	}

	updatedProduct, err := h.productService.Update(r.Context(), id, req)
	if err != nil {
		if err.Error() == "produk tidak ditemukan" {
			response.WriteJSON(w, http.StatusNotFound, "error_not_found", err.Error())
		} else {
			response.WriteJSON(w, http.StatusInternalServerError, "error_internal", err.Error())
		}
		return
	}
	response.WriteJSON(w, http.StatusOK, "success_updated", updatedProduct)
}

func (h *ProductHandler) HandleDeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.WriteJSON(w, http.StatusBadRequest, "error_bad_request", "ID Produk diperlukan")
		return
	}

	err := h.productService.Delete(r.Context(), id)
	if err != nil {
		response.WriteJSON(w, http.StatusInternalServerError, "error_internal", err.Error())
		return
	}
	response.WriteJSON(w, http.StatusOK, "success_deleted", "Produk berhasil dihapus")
}

func (h *ProductHandler) HandleUploadURL(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.WriteJSON(w, http.StatusBadRequest, "error_bad_request", "ID Produk diperlukan")
		return
	}

	url, err := h.productService.GetUploadURL(r.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.WriteJSON(w, http.StatusNotFound, "error_not_found", "Produk tidak ditemukan")
		} else {
			response.WriteJSON(w, http.StatusInternalServerError, "error_internal", err.Error())
		}
		return
	}
	
	response.WriteJSON(w, http.StatusOK, "success", map[string]string{"upload_url": url})
}	