
// main_test.go :
package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
	"strconv"
)

func TestHandlers(t *testing.T) {
    tests := []struct {
        name           string
        handler        http.HandlerFunc
        expectedStatus int
        expectedBody   string
        checkNumber    bool
    }{
        {"Home", home, http.StatusOK, "Welcome to the Shapes API", false},
        {"Health", health, http.StatusOK, "Server is running", false},
        {"About", about, http.StatusOK, "Genevieve", false},
        {"Time", timeHandler, http.StatusOK, "", false},
        {"Random", randomHandler, http.StatusOK, "", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            req := httptest.NewRequest("GET", "/", nil)
            rr := httptest.NewRecorder()

            tt.handler.ServeHTTP(rr, req)

            if rr.Code != tt.expectedStatus {
                t.Errorf("status got %v, expected %v", rr.Code, tt.expectedStatus)
            }

			if tt.checkNumber {
				if _, err := strconv.Atoi(rr.Body.String()); err != nil {
					t.Errorf("response is not a number: %v", rr.Body.String())
				}
			} else if tt.expectedBody != ""  {
				if rr.Body.String() != tt.expectedBody {
                t.Errorf("got %v, expected %v", rr.Body.String(), tt.expectedBody)
                }
			}
        })
    }
}

  
	
