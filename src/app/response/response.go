package response

import "net/http"

func Successs(data any, message string)(int, any){
	return http.StatusOK, map[string]any{
		"status":  "success",
		"message": message,
		"data":    data,
	}
}
func Error(status int, message string)(int, any){
	return status, map[string]any{
		"status":  "error",
		"message": message,
	}
}