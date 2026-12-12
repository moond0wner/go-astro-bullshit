package transport_http

import (
	"context"
	"net/http"

	"github.com/moond0wner/go-astro-bullshit/internal/domain"
	core_logger "github.com/moond0wner/go-astro-bullshit/internal/logger"
	http_request "github.com/moond0wner/go-astro-bullshit/internal/transport/http/request"
	http_response "github.com/moond0wner/go-astro-bullshit/internal/transport/http/response"
)

type HoroscopeService interface {
	GetDailyHoroscope(ctx context.Context, dateBorn string, rawSignOrDate string, role string) (domain.Horoscope, error)
}

type Handler struct {
	service HoroscopeService
}

func NewHandler(service HoroscopeService) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Routes() []route {
	return []route{
		{
			Method:  http.MethodPost,
			Path:    "/astro",
			Handler: h.GetHoroscope,
		},
	}
}

type GetHoroscopeRequest struct {
	DateBorn string `json:"date_born"`
	Zodiac   string `json:"zodiac"`
	Role     string `json:"role"` //  QA, DevOps, Backend, PM и т.д.
}

type GetHoroscopeResponse struct {
	Zodiac          string `json:"zodiac"`
	Advice          string `json:"advice"`
	ProdCrashRisk   string `json:"prod_crash_risk"`
	LuckyHTTPStatus string `json:"lucky_http_status"`
	KarmicStack     string `json:"karmic_stack"`
}

func (h *Handler) GetHoroscope(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := http_response.NewHTTPResponseHandler(log, w)

	var request GetHoroscopeRequest

	if err := http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(http_response.ErrInvalidArgument, "failed to decode and validate http request")
		return
	}

	rawZodiacInput := request.Zodiac
	if rawZodiacInput == "" {
		rawZodiacInput = request.DateBorn
	}

	if rawZodiacInput == "" {
		responseHandler.ErrorResponse(http_response.ErrInvalidArgument, "either zodiac or date_born must be provided")
		return
	}

	horoscope, err := h.service.GetDailyHoroscope(ctx, request.DateBorn, rawZodiacInput, request.Role)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get daily horoscope")
		return
	}

	response := GetHoroscopeResponse{
		Zodiac:          horoscope.Zodiac,
		Advice:          horoscope.Advice,
		ProdCrashRisk:   horoscope.ProdCrashRisk,
		LuckyHTTPStatus: horoscope.LuckyHTTPStatus,
		KarmicStack:     horoscope.KarmicStack,
	}

	responseHandler.JSONResponse(response, http.StatusOK)
}
