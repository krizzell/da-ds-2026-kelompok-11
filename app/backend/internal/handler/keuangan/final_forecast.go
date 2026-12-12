package keuanganhttp

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

func (s FinalServer) forecast(w http.ResponseWriter, r *http.Request, _ FinalIdentity, _ string) {
	id := r.URL.Query().Get("huriaId")
	if !finalHuriaID(id) {
		finalError(w, 400, "ID Huria tidak valid")
		return
	}
	_, _, ok := s.managedReportingFinance(w, r, id)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	python := os.Getenv("HKBP_PYTHON")
	if python == "" {
		python = filepath.Join("..", "..", ".venv", "bin", "python")
		if runtime.GOOS == "windows" {
			python = filepath.Join("..", "..", ".venv", "Scripts", "python.exe")
		}
	}
	cmd := exec.CommandContext(ctx, python, filepath.Join("..", "analytics", "forecast.py"), "--owner", id)
	raw, err := cmd.Output()
	if err != nil {
		finalError(w, 503, "Prediksi belum tersedia. Periksa cakupan model, environment Python dan warehouse.")
		return
	}
	var output struct {
		HuriaID    string `json:"huriaId"`
		Month      string `json:"month"`
		Through    string `json:"through"`
		FitThrough string `json:"fitThrough"`
		Model      string `json:"model"`
		Amount     int64  `json:"amount"`
	}
	if json.Unmarshal(raw, &output) != nil || output.HuriaID != id || output.Amount < 0 || output.Month == "" {
		finalError(w, 503, "Hasil model tidak valid")
		return
	}
	finalJSON(w, 200, output)
}
