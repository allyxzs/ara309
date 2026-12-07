package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
)

const version = "1.0.0"

type Point struct { Label string `json:"label"`; Value float64 `json:"value"` }
type Result struct {
	Count int `json:"count"`; Mean float64 `json:"mean"`; Slope float64 `json:"slope"`
	Intercept float64 `json:"intercept"`; R2 float64 `json:"r2"`; Forecast []float64 `json:"forecast"`
	MovingAverage []float64 `json:"movingAverage"`; ResidualStdDev float64 `json:"residualStdDev"`
}
type Request struct { Values []Point `json:"values"`; Periods int `json:"periods"`; Window int `json:"window"` }

func analyze(points []Point, periods, window int) (Result, error) {
	n := len(points)
	if n < 2 { return Result{}, errors.New("informe ao menos dois valores") }
	if n > 5000 { return Result{}, errors.New("o limite é de 5.000 observações") }
	if periods < 0 || periods > 60 { return Result{}, errors.New("períodos de previsão deve estar entre 0 e 60") }
	if window < 1 || window > n { return Result{}, errors.New("janela deve estar entre 1 e o total de observações") }
	var sx, sy float64
	for i, p := range points { if math.IsNaN(p.Value) || math.IsInf(p.Value, 0) { return Result{}, fmt.Errorf("valor inválido na observação %d", i+1) }; sx += float64(i); sy += p.Value }
	mean := sy / float64(n); xmean := sx / float64(n)
	var cov, xvar, total, residual float64
	for i, p := range points { dx := float64(i)-xmean; dy := p.Value-mean; cov += dx*dy; xvar += dx*dx; total += dy*dy }
	slope := cov / xvar; intercept := mean - slope*xmean
	if total == 0 { total = 0 }
	if total > 0 { for i, p := range points { e := p.Value - (intercept+slope*float64(i)); residual += e*e } }
	r2 := 1.0
	if total > 0 { r2 = 1-residual/total }
	out := Result{Count:n, Mean:mean, Slope:slope, Intercept:intercept, R2:r2, ResidualStdDev:math.Sqrt(residual/float64(n)), Forecast:make([]float64, periods), MovingAverage:make([]float64, n)}
	for h := 0; h < periods; h++ { out.Forecast[h] = intercept+slope*float64(n+h) }
	for i := range points { start := i-window+1; if start < 0 { start = 0 }; var sum float64; for j:=start; j<=i; j++ { sum += points[j].Value }; out.MovingAverage[i] = sum/float64(i-start+1) }
	return out, nil
}

func main() {
	serve := flag.Bool("serve", false, "inicia a interface web"); addr := flag.String("addr", ":8080", "endereço do servidor web"); csvPath := flag.String("csv", "", "analisa uma coluna numérica de um CSV"); periods := flag.Int("periods", 3, "períodos a prever (CLI)"); flag.Parse()
	if *serve { startServer(*addr); return }
	if *csvPath != "" { points, err := readCSV(*csvPath); fatalIf(err); result, err := analyze(points,*periods,3); fatalIf(err); enc:=json.NewEncoder(os.Stdout); enc.SetIndent("","  "); fatalIf(enc.Encode(result)); return }
	fmt.Printf("ARA 309 TrendLab v%s\nUso: go run . -serve | go run . -csv dados.csv -periods 3\n", version)
}

func fatalIf(err error) { if err != nil { log.Fatal(err) } }

func readCSV(path string) ([]Point,error) {
	f,err:=os.Open(path); if err!=nil{return nil,err}; defer f.Close()
	r:=csv.NewReader(f); r.TrimLeadingSpace=true; rows,err:=r.ReadAll(); if err!=nil{return nil,err}; if len(rows)==0{return nil,errors.New("CSV vazio")}
	start:=0; col:=0; if len(rows[0])>1 { for i,h:=range rows[0] { if strings.EqualFold(strings.TrimSpace(h),"value") || strings.EqualFold(strings.TrimSpace(h),"valor") { col=i; break } }; if _,e:=strconv.ParseFloat(strings.TrimSpace(rows[0][col]),64); e!=nil { start=1 } }
	points:=[]Point{}; for i,row:=range rows[start:] { if len(row)<=col {return nil,fmt.Errorf("linha %d sem coluna numérica",i+start+1)}; v,e:=strconv.ParseFloat(strings.TrimSpace(row[col]),64); if e!=nil{return nil,fmt.Errorf("linha %d: %w",i+start+1,e)}; label:=strconv.Itoa(i+1); if len(row)>0 && strings.TrimSpace(row[0])!="" { label=strings.TrimSpace(row[0]) }; points=append(points,Point{label,v}) }; return points,nil
}

func startServer(addr string) {
	mux:=http.NewServeMux()
	mux.Handle("/",http.FileServer(http.Dir("web")))
	mux.HandleFunc("/api/health",func(w http.ResponseWriter,r *http.Request){writeJSON(w,map[string]string{"status":"ok","agent":"ARA 309 TrendLab","version":version})})
	mux.HandleFunc("/api/analyze",func(w http.ResponseWriter,r *http.Request){ if r.Method!=http.MethodPost {http.Error(w,"use POST",http.StatusMethodNotAllowed);return}; r.Body=http.MaxBytesReader(w,r.Body,1<<20); defer r.Body.Close(); var req Request; dec:=json.NewDecoder(r.Body); dec.DisallowUnknownFields(); if err:=dec.Decode(&req); err!=nil {http.Error(w,"JSON inválido: "+err.Error(),http.StatusBadRequest);return}; if err:=ensureEOF(dec);err!=nil{http.Error(w,"envie apenas um objeto JSON",http.StatusBadRequest);return}; result,err:=analyze(req.Values,req.Periods,req.Window);if err!=nil{http.Error(w,err.Error(),http.StatusUnprocessableEntity);return};writeJSON(w,result) })
	log.Printf("ARA 309 TrendLab v%s disponível em http://localhost%s",version,addr); log.Fatal(http.ListenAndServe(addr,mux))
}
func ensureEOF(d *json.Decoder) error { var x any; if err:=d.Decode(&x); err!=io.EOF { if err==nil{return errors.New("conteúdo extra")};return err }; return nil }
func writeJSON(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.Header().Set("X-Content-Type-Options","nosniff");_ = json.NewEncoder(w).Encode(v)}
