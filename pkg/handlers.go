package pkg

import (
	"net/http"
)

const web = "./web"

func GetWebFiles(res http.ResponseWriter, req *http.Request) {
	http.FileServer((http.Dir(web)))
}
