package handlers

import (
	"concurrent-analytics/cache"
	"concurrent-analytics/counter"
	"concurrent-analytics/logger"
	"concurrent-analytics/utils"
	"net/http"
)

var Analytics = cache.NewCache()
var C counter.Count
var logchain = logger.StartLogger()

func Homefunc(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		logchain <- "INvalid Url"
		utils.Error(w, http.StatusBadRequest, "Not a valid URL")
		return
	}
	Analytics.Increment(url) // rwmutex
	C.Increment()            // atmoic counter
	logchain <- "Incremented the counters"
	utils.JSON(w, http.StatusOK, map[string]int{
		"updatedCounter":       Analytics.Get(url),
		"updatedGlobalCounter": C.Get(),
	})

}

func Visits(w http.ResponseWriter, r *http.Request) {
	atomicValue := C.Get()
	allCachedData := Analytics.GetAll()

	logchain <- "Read and send the cached and global data"
	utils.JSON(w, http.StatusOK, map[string]interface{}{
		"Global Atomic Value":              atomicValue,
		"All cached data with there count": allCachedData,
	})

}
