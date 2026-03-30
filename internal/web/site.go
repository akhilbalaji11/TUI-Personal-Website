package web

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"ssh-tui-website/internal/content"
)

//go:embed templates/*.html static/*
var siteFS embed.FS

var pageTemplate = template.Must(
	template.New("index.html").Funcs(template.FuncMap{
		"join": strings.Join,
	}).ParseFS(siteFS, "templates/*.html"),
)

type pageData struct {
	Profile       *content.Profile
	Creations     *content.Creations
	Contacts      *content.Contacts
	PortraitLines []template.HTML
	TitleLines    []string
	SSH           sshAccess
}

type sshAccess struct {
	Mode        string
	Host        string
	Command     string
	NetworkHint string
}

func NewServer() (http.Handler, error) {
	root, err := detectProjectRoot()
	if err != nil {
		return nil, err
	}

	page, err := loadPageData(root)
	if err != nil {
		return nil, err
	}

	staticFS, err := fs.Sub(siteFS, "static")
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		pageWithAccess := *page
		pageWithAccess.SSH = buildSSHAccess(r)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := pageTemplate.ExecuteTemplate(w, "index.html", &pageWithAccess); err != nil {
			http.Error(w, "failed to render page", http.StatusInternalServerError)
		}
	})

	return mux, nil
}

func loadPageData(root string) (*pageData, error) {
	profile, err := content.LoadProfile(filepath.Join(root, "content", "profile.yaml"))
	if err != nil {
		return nil, err
	}

	creations, err := content.LoadCreations(filepath.Join(root, "content", "creations.yaml"))
	if err != nil {
		return nil, err
	}

	contacts, err := content.LoadContacts(filepath.Join(root, "content", "contacts.yaml"))
	if err != nil {
		return nil, err
	}

	portraitLines, err := loadPortrait(filepath.Join(root, "assets", "generated", "portrait.txt"))
	if err != nil {
		return nil, err
	}

	titleLines, err := loadTitle(filepath.Join(root, "assets", "generated", "title.txt"))
	if err != nil {
		return nil, err
	}

	return &pageData{
		Profile:       profile,
		Creations:     creations,
		Contacts:      contacts,
		PortraitLines: portraitLines,
		TitleLines:    titleLines,
	}, nil
}

func buildSSHAccess(r *http.Request) sshAccess {
	publicHost := strings.TrimSpace(os.Getenv("PUBLIC_SSH_HOST"))
	publicPort := strings.TrimSpace(os.Getenv("PUBLIC_SSH_PORT"))
	if publicPort == "" {
		publicPort = "22"
	}

	requestHost := r.Host
	if h := strings.TrimSpace(requestHost); h != "" {
		if host, _, err := net.SplitHostPort(h); err == nil {
			requestHost = host
		}
	}

	if publicHost != "" {
		command := "ssh -6 " + publicHost
		if publicPort != "" && publicPort != "22" {
			command = "ssh -6 -p " + publicPort + " " + publicHost
		}
		return sshAccess{
			Mode:        "IPv6 Experimental",
			Host:        publicHost,
			Command:     command,
			NetworkHint: "Works best on networks with end-to-end IPv6. If a friend's laptop cannot connect, their network likely does not support IPv6 yet.",
		}
	}

	localHost := "localhost"
	if requestHost != "" && requestHost != "127.0.0.1" && requestHost != "::1" {
		localHost = requestHost
	}

	sshPort := strings.TrimSpace(os.Getenv("SSH_PORT"))
	if sshPort == "" {
		sshPort = "2222"
	}

	return sshAccess{
		Mode:        "Local / LAN",
		Host:        localHost,
		Command:     "ssh -p " + sshPort + " " + localHost,
		NetworkHint: "For local testing, use the SSH port exposed by the app on your machine or LAN host.",
	}
}

func detectProjectRoot() (string, error) {
	if appRoot := strings.TrimSpace(os.Getenv("APP_ROOT")); appRoot != "" {
		if dirExists(filepath.Join(appRoot, "content")) && dirExists(filepath.Join(appRoot, "assets")) {
			return appRoot, nil
		}
	}

	start, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}

	dir := start
	for {
		if dirExists(filepath.Join(dir, "content")) &&
			dirExists(filepath.Join(dir, "assets")) {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("could not find project root from %s", start)
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
