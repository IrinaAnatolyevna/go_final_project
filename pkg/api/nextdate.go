package api

import (
        "log"
	"net/http"
	"time"

	scheduler "github.com/IrinaAnatolyevna/go_final_project/pkg/scheduler"
)

const dateLayout = "20060102"

func nextDayHandler(w http.ResponseWriter, r *http.Request) {

	// параметры
	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	var err error

	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(dateLayout, nowStr)
		if err != nil {
			http.Error(w, "invalid now", http.StatusBadRequest)
			return
		}
	}

	//
	next, err := scheduler.NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

        w.Header().Set("Content-Type", "text/plain; charset=utf-8")
        w.WriteHeader(http.StatusOK)

        if _, err := w.Write([]byte(next)); err != nil {
            // хотя бы логируем
            log.Println("write error:", err)
            return
        }
}
