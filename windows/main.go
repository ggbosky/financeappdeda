// Moje peníze pro Windows.
//
// Malý program bez instalace: po spuštění otevře aplikaci v prohlížeči
// (běží jen na tomto počítači, na adrese 127.0.0.1) a zápisy ukládá do
// souboru data.json vedle sebe. Každý den, kdy se něco změní, uloží kopii
// do složky "zalohy". Když stránku nikdo delší dobu nemá otevřenou,
// program se sám ukončí.
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

const (
	preferredPort = 47813
	pingAnswer    = "moje-penize"
	idleTimeout   = 15 * time.Minute // bez otevřené stránky se program ukončí
	startTimeout  = 5 * time.Minute  // když se stránka vůbec neotevře
	keepBackups   = 120              // kolik denních záloh nechat
	maxBody       = 20 << 20
)

type app struct {
	dir       string
	dataPath  string
	backupDir string
	host      string // "127.0.0.1:port", jediná povolená adresa

	mu       sync.Mutex
	lastSeen time.Time
	seen     bool
}

func main() {
	exe, dir, err := exePath()
	if err != nil {
		fail("Nepodařilo se zjistit, kde program leží.\n\n" + err.Error())
	}
	embedded := readEmbedded(exe)
	if runsFromTemp(dir) {
		// Spuštěno přímo ze ZIPu: program se sám přesune do Dokumentů a spustí se odtamtud.
		installFromZip(exe, dir, embedded)
		return
	}
	seedIfFirstRun(dir, embedded)

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", preferredPort))
	if err != nil {
		// Program už nejspíš běží: jen otevřeme prohlížeč.
		if isOurs(preferredPort) {
			openBrowser(fmt.Sprintf("http://127.0.0.1:%d/", preferredPort))
			return
		}
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fail("Program se nepodařilo spustit.\n\n" + err.Error())
		}
	}

	a := &app{
		dir:       dir,
		dataPath:  filepath.Join(dir, "data.json"),
		backupDir: filepath.Join(dir, "zalohy"),
		host:      ln.Addr().String(),
		lastSeen:  time.Now(),
	}
	if err := a.checkWritable(); err != nil {
		fail("Do složky programu se nedá zapisovat, zápisy by se neuložily.\n\n" +
			"Přesuňte složku Moje penize třeba do Dokumentů nebo na plochu.\n\n" + err.Error())
	}

	go a.watchIdle()
	go openBrowser("http://" + a.host + "/")

	srv := &http.Server{Handler: a.routes(), ReadHeaderTimeout: 10 * time.Second}
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fail("Program se neočekávaně zastavil.\n\n" + err.Error())
	}
}

func (a *app) routes() http.Handler {
	web, _ := fs.Sub(webFS, "web")
	files := http.FileServer(http.FS(web))
	mux := http.NewServeMux()
	mux.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) {
		a.touch()
		noStore(w)
		io.WriteString(w, pingAnswer)
	})
	mux.HandleFunc("/api/data", a.data)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			noStore(w)
		} else {
			w.Header().Set("Cache-Control", "max-age=86400")
		}
		files.ServeHTTP(w, r)
	})
	return a.guard(mux)
}

// guard pustí jen požadavky z této aplikace: správná adresa (proti DNS
// rebindingu), stejný původ a pro změny vlastní hlavička, kterou cizí
// webová stránka bez povolení poslat nemůže.
func (a *app) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != a.host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+a.host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("X-Moje-Penize") != "1" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func (a *app) data(w http.ResponseWriter, r *http.Request) {
	a.touch()
	noStore(w)
	switch r.Method {
	case http.MethodGet:
		b, err := os.ReadFile(a.dataPath)
		if errors.Is(err, fs.ErrNotExist) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(b)

	case http.MethodPut:
		b, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
		if err != nil || len(b) > maxBody {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		var doc struct {
			Items []json.RawMessage `json:"items"`
		}
		if json.Unmarshal(b, &doc) != nil || doc.Items == nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if err := writeAtomic(a.dataPath, b); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		a.dailyBackup(b)
		w.WriteHeader(http.StatusNoContent)

	case http.MethodDelete:
		// „Smazat všechno“: data se nevyhodí, jen se odloží do zálohy.
		a.mu.Lock()
		defer a.mu.Unlock()
		if b, err := os.ReadFile(a.dataPath); err == nil {
			os.MkdirAll(a.backupDir, 0o755)
			name := "smazano-" + time.Now().Format("2006-01-02-150405") + ".json"
			if err := writeAtomic(filepath.Join(a.backupDir, name), b); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if err := os.Remove(a.dataPath); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "method", http.StatusMethodNotAllowed)
	}
}

func (a *app) dailyBackup(b []byte) {
	if err := os.MkdirAll(a.backupDir, 0o755); err != nil {
		return
	}
	name := "penize-zaloha-" + time.Now().Format("2006-01-02") + ".json"
	writeAtomic(filepath.Join(a.backupDir, name), b)

	entries, err := os.ReadDir(a.backupDir)
	if err != nil {
		return
	}
	var daily []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "penize-zaloha-") && strings.HasSuffix(e.Name(), ".json") {
			daily = append(daily, e.Name())
		}
	}
	sort.Strings(daily)
	for len(daily) > keepBackups {
		os.Remove(filepath.Join(a.backupDir, daily[0]))
		daily = daily[1:]
	}
}

func (a *app) checkWritable() error {
	p := filepath.Join(a.dir, ".zkouska-zapisu")
	if err := os.WriteFile(p, []byte("ok"), 0o644); err != nil {
		return err
	}
	return os.Remove(p)
}

func (a *app) touch() {
	a.mu.Lock()
	a.lastSeen, a.seen = time.Now(), true
	a.mu.Unlock()
}

func (a *app) watchIdle() {
	for range time.Tick(30 * time.Second) {
		a.mu.Lock()
		limit := startTimeout
		if a.seen {
			limit = idleTimeout
		}
		idle := time.Since(a.lastSeen) > limit
		a.mu.Unlock()
		if idle {
			os.Exit(0)
		}
	}
}

func writeAtomic(path string, b []byte) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, bytes.NewReader(b)); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

func noStore(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }

func exePath() (string, string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", "", err
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return p, filepath.Dir(p), nil
}

// Průzkumník Windows (i 7-Zip) spouští program z nerozbaleného ZIPu v dočasné složce.
func runsFromTemp(dir string) bool {
	tmp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		tmp = os.TempDir()
	}
	rel, err := filepath.Rel(strings.ToLower(tmp), strings.ToLower(dir))
	if err == nil && !strings.HasPrefix(rel, "..") {
		return true
	}
	return strings.Contains(strings.ToLower(dir), `\appdata\local\temp\`)
}

// Zápisy přibalené přímo na konec .exe (dělá to stránka při stahování ZIPu),
// aby se neztratily, ani když se ze ZIPu vybalí jen samotný program.
// Konec souboru: data + "\nMOJE-PENIZE-DATA::" + délka (12 číslic) + "\n".
const trailerTag = "\nMOJE-PENIZE-DATA::"
const trailerLen int64 = int64(len(trailerTag) + 12 + 1)

func readEmbedded(exe string) []byte {
	f, err := os.Open(exe)
	if err != nil {
		return nil
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.Size() < trailerLen {
		return nil
	}
	tail := make([]byte, trailerLen)
	if _, err := f.ReadAt(tail, st.Size()-trailerLen); err != nil || !bytes.HasPrefix(tail, []byte(trailerTag)) {
		return nil
	}
	var n int64
	if _, err := fmt.Sscanf(string(tail[len(trailerTag):len(trailerTag)+12]), "%d", &n); err != nil || n <= 0 || n > maxBody || n > st.Size()-trailerLen {
		return nil
	}
	b := make([]byte, n)
	if _, err := f.ReadAt(b, st.Size()-trailerLen-n); err != nil || !json.Valid(b) {
		return nil
	}
	return b
}

// Při úplně prvním spuštění (ještě není data.json ani složka zalohy)
// se použijí zápisy přibalené v programu.
func seedIfFirstRun(dir string, embedded []byte) {
	if embedded == nil {
		return
	}
	if _, err := os.Stat(filepath.Join(dir, "data.json")); err == nil {
		return
	}
	if _, err := os.Stat(filepath.Join(dir, "zalohy")); err == nil {
		return
	}
	if writeAtomic(filepath.Join(dir, "data.json"), embedded) == nil {
		os.MkdirAll(filepath.Join(dir, "zalohy"), 0o755)
		writeAtomic(filepath.Join(dir, "zalohy", "penize-zaloha-"+time.Now().Format("2006-01-02")+".json"), embedded)
	}
}

func installFromZip(exe, from string, embedded []byte) {
	home, err := os.UserHomeDir()
	if err != nil {
		fail("Rozbalte prosím ZIP (pravým tlačítkem, „Extrahovat vše“) a spusťte program z rozbalené složky.")
	}
	base := filepath.Join(home, "Documents")
	if st, err := os.Stat(base); err != nil || !st.IsDir() {
		base = home
	}
	target := filepath.Join(base, "Moje penize")
	if err := os.MkdirAll(filepath.Join(target, "zalohy"), 0o755); err != nil {
		fail("Program se nepodařilo uložit do Dokumentů.\n\nRozbalte prosím ZIP ručně (pravým tlačítkem, „Extrahovat vše“).\n\n" + err.Error())
	}

	data := embedded
	if b, err := os.ReadFile(filepath.Join(from, "data.json")); err == nil && json.Valid(b) {
		data = b
	}
	day := time.Now().Format("2006-01-02")
	existing := filepath.Join(target, "data.json")
	msg := "Program Moje peníze je uložený ve složce:\n\n" + target + "\n\n"
	if _, err := os.Stat(existing); err == nil {
		// Už tam zápisy jsou: nepřepisujeme je, ty ze ZIPu jen odložíme do záloh.
		if data != nil {
			writeAtomic(filepath.Join(target, "zalohy", "ze-zipu-"+day+".json"), data)
		}
		msg += "Vaše dosavadní zápisy zůstaly beze změny. Zápisy ze staženého ZIPu jsou pro jistotu ve složce zalohy.\n\n"
	} else if data != nil {
		writeAtomic(existing, data)
		writeAtomic(filepath.Join(target, "zalohy", "penize-zaloha-"+day+".json"), data)
	}

	newExe := filepath.Join(target, "Moje penize.exe")
	if err := copyFile(exe, newExe); err != nil {
		if !isOurs(preferredPort) { // běžící program soubor drží; jinak je to opravdová chyba
			fail("Program se nepodařilo uložit do Dokumentů.\n\nRozbalte prosím ZIP ručně (pravým tlačítkem, „Extrahovat vše“).\n\n" + err.Error())
		}
	}
	if b, err := os.ReadFile(filepath.Join(from, "Navod.txt")); err == nil {
		os.WriteFile(filepath.Join(target, "Navod.txt"), b, 0o644)
	}

	info(msg + "Příště ho spouštějte odtamtud: otevřete Dokumenty, složku „Moje penize“ a dvakrát klikněte na „Moje penize.exe“.")
	if isOurs(preferredPort) {
		openBrowser(fmt.Sprintf("http://127.0.0.1:%d/", preferredPort))
		return
	}
	if err := startDetached(newExe, target); err != nil {
		fail("Program se nepodařilo spustit.\n\n" + err.Error())
	}
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := writeAtomic(dst, b); err != nil {
		return err
	}
	return os.Chmod(dst, 0o755) // na Windows bez významu, jinde nutné ke spuštění
}

func isOurs(port int) bool {
	c := http.Client{Timeout: 2 * time.Second}
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/api/ping", port), nil)
	res, err := c.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 64))
	return string(b) == pingAnswer
}
