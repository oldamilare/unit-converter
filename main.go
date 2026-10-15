package main

import (
	"bytes"
	"embed"
	"flag"
	"html/template"
	"log"
	"net/http"
	"strings"
)

//go:embed templates static
var assets embed.FS

var page = template.Must(template.ParseFS(assets, "templates/page.html"))

type pageData struct {
	Categories []*category
	Current    *category
	Value      string
	From, To   string
	Result     string
	Error      string
}

func pageHandler(cat *category) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := pageData{
			Categories: categories,
			Current:    cat,
			From:       cat.Units[0].Key,
			To:         cat.Units[1].Key,
		}

		switch r.Method {
		case http.MethodGet, http.MethodHead:
			// just show the form
		case http.MethodPost:
			r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Couldn't read the form.", http.StatusBadRequest)
				return
			}
			data.Value = strings.TrimSpace(r.PostFormValue("value"))
			data.From = r.PostFormValue("from")
			data.To = r.PostFormValue("to")
			data.Result, data.Error = cat.Run(data.Value, data.From, data.To)
		default:
			w.Header().Set("Allow", "GET, HEAD, POST")
			http.Error(w, "Method not allowed.", http.StatusMethodNotAllowed)
			return
		}

		var buf bytes.Buffer
		if err := page.Execute(&buf, data); err != nil {
			log.Println("template:", err)
			http.Error(w, "Something went wrong.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		buf.WriteTo(w)
	}
}

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/"+categories[0].Slug, http.StatusFound)
	})
	for _, cat := range categories {
		mux.HandleFunc("/"+cat.Slug, pageHandler(cat))
	}
	mux.Handle("/static/", http.FileServer(http.FS(assets)))

	log.Printf("Unit converter running at http://localhost%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
