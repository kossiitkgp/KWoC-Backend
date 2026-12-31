package utils

import (
    "encoding/json"
    "net/http"
)

type HTTPMessage struct {
    StatusCode int    `json:"status_code"`
    Message    string `json:"message"`
}

func DecodeJSONBody(r *http.Request, data any) error {
    defer r.Body.Close()
    return json.NewDecoder(r.Body).Decode(data)
}

func writeJSONResponse(
    r *http.Request,
    w http.ResponseWriter,
    status int,
    response any,
) {
    resJSON, err := json.Marshal(response)
    if err != nil {
        LogErr(r, err, "Error generating response JSON.")
        http.Error(
            w,
            http.StatusText(http.StatusInternalServerError),
            http.StatusInternalServerError,
        )
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)

    if _, err := w.Write(resJSON); err != nil {
        LogErr(r, err, "Error writing the response.")
    }
}

func RespondWithJson(r *http.Request, w http.ResponseWriter, response any) {
    writeJSONResponse(r, w, http.StatusOK, response)
}

func RespondWithHTTPMessage(
    r *http.Request,
    w http.ResponseWriter,
    status int,
    message string,
) {
    res := HTTPMessage{
        StatusCode: status,
        Message:    message,
    }

    writeJSONResponse(r, w, status, res)
}
