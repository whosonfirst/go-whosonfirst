package www

import (
	"io/fs"
	"net/http"
	"os"
)

// StaticHandler returns an http.Handler that serves the files in 'static_fs'.
func StaticHandler(static_fs fs.FS) http.Handler {
	http_fs := http.FS(static_fs)
	return http.FileServer(http_fs)
}

// DataHandler returns an http.Handler that serves the files in 'data_root'.
func DataHandler(data_root *os.Root) http.Handler {
	http_fs := http.FS(data_root.FS())
	return http.FileServer(http_fs)
}
