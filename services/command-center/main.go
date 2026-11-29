package main

import (
 "context"
 "encoding/json"
 "fmt"
 "html/template"
 "io"
 "log"
 "math"
 "net/http"
 "net/url"
 "os"
 "strconv"
 "sync"
 "time"
 _ "embed"
)

//go:embed dashboard.html
var page string

type check struct { Name, URL, Scope string }
type metric struct { Name, Query, Unit string }
type reading struct { Name string; Value string; Scope string; OK bool }
type snapshot struct {
 ObservedAt time.Time
 Services []reading
 Metrics []reading
}
var checks=[]check{
 {"Ingestion","http://ingest:8081/readyz","Kafka leader and Redis admission"},
 {"Workflow","http://workflow:8082/readyz","PostgreSQL and OPA policy"},
 {"Policy engine","http://opa:8181/health","OPA HTTP health"},
 {"Fixture","http://fixture:8083/healthz","Synthetic repair adapter"},
 {"Prometheus","http://prometheus:9090/-/ready","Metrics query service"},
 {"Grafana","http://grafana:3000/api/health","Dashboard service"},
 {"Jaeger","http://jaeger:16686/jaeger/","Tracing interface"},
 {"LocalStack","http://localstack:4566/_localstack/health","Emulator HTTP health; not an archive verification"},
}
var metrics=[]metric{
 {"HTTP requests / sec","sum(rate(aether_http_requests_total[2m]))",""},
 {"HTTP p95 latency","histogram_quantile(0.95, sum by (le) (rate(aether_http_request_duration_seconds_bucket[2m]))) * 1000","ms"},
 {"Pending outbox","max(aether_outbox_pending) and on() (min(aether_queue_collection_success)==1)",""},
 {"Pending repairs","max(aether_remediation_pending) and on() (min(aether_queue_collection_success)==1)",""},
 {"Failed repairs","max(aether_remediation_failed) and on() (min(aether_queue_collection_success)==1)",""},
 {"Oldest outbox item","max(aether_outbox_oldest_seconds) and on() (min(aether_queue_collection_success)==1)","s"},
}
type collector struct{
 client *http.Client
 checks []check
 metrics []metric
 prometheus string
 mu sync.Mutex
 current snapshot
}
func newCollector()*collector{
 tr:=http.DefaultTransport.(*http.Transport).Clone()
 tr.Proxy=nil
 return &collector{client:&http.Client{Timeout:3*time.Second,Transport:tr,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}},checks:checks,metrics:metrics,prometheus:"http://prometheus:9090"}
}
func (c *collector) probe(ctx context.Context,ch check)reading{
 r:=reading{Name:ch.Name,Scope:ch.Scope,Value:"Unavailable"}
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,ch.URL,nil);if err!=nil{return r}
 resp,err:=c.client.Do(req);if err!=nil{return r}
 defer resp.Body.Close()
 _,_=io.Copy(io.Discard,io.LimitReader(resp.Body,4096))
 if resp.StatusCode==200 {r.OK=true;r.Value="Ready / reachable"} else {r.Value=fmt.Sprintf("HTTP %d",resp.StatusCode)}
 return r
}
func(c *collector) query(ctx context.Context,m metric)reading{
 r:=reading{Name:m.Name,Value:"No current data",Scope:"Prometheus instant query"}
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,c.prometheus+"/api/v1/query?"+url.Values{"query":{m.Query}}.Encode(),nil);if err!=nil{return r}
 resp,err:=c.client.Do(req);if err!=nil{return r}
 defer resp.Body.Close()
 if resp.StatusCode!=200{return r}
 var v struct{
  Status string
  Data struct{ResultType string;Result []struct{Value []json.RawMessage}}
 }
 if json.NewDecoder(io.LimitReader(resp.Body,65536)).Decode(&v)!=nil || v.Status!="success" || v.Data.ResultType!="vector" || len(v.Data.Result)!=1 || len(v.Data.Result[0].Value)!=2{return r}
 var stamp float64;var raw string
 if json.Unmarshal(v.Data.Result[0].Value[0],&stamp)!=nil||json.Unmarshal(v.Data.Result[0].Value[1],&raw)!=nil{return r}
 if age:=float64(time.Now().Unix())-stamp;age>60||age< -10{return r}
 n,err:=strconv.ParseFloat(raw,64);if err!=nil||math.IsNaN(n)||math.IsInf(n,0)||n<0{return r}
 r.OK=true;r.Value=fmt.Sprintf("%.2f",n);if m.Unit!=""{r.Value+=" "+m.Unit}
 return r
}
func(c *collector) refresh(ctx context.Context){
 s:=snapshot{ObservedAt:time.Now().UTC(),Services:make([]reading,len(c.checks)),Metrics:make([]reading,len(c.metrics))}
 var wg sync.WaitGroup
 for i,ch:=range c.checks{wg.Add(1);go func(){defer wg.Done();s.Services[i]=c.probe(ctx,ch)}()}
 for i,m:=range c.metrics{wg.Add(1);go func(){defer wg.Done();s.Metrics[i]=c.query(ctx,m)}()}
 wg.Wait()
 c.mu.Lock();c.current=s;c.mu.Unlock()
}
func(c *collector) read()snapshot{c.mu.Lock();defer c.mu.Unlock();return c.current}
func(c *collector) handler()http.Handler{
 tpl:=template.Must(template.New("dashboard").Parse(page))
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("X-Frame-Options","DENY")
  w.Header().Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
  if r.Method!=http.MethodGet{w.Header().Set("Allow","GET");http.Error(w,"method not allowed",405);return}
  s:=c.read()
  switch r.URL.Path{
  case "/healthz":if s.ObservedAt.IsZero()||time.Since(s.ObservedAt)>45*time.Second{http.Error(w,"no recent snapshot",503);return};w.WriteHeader(200)
  case "/api/v1/status":w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(s)
  case "/":w.Header().Set("Content-Type","text/html; charset=utf-8");if err:=tpl.Execute(w,s);err!=nil{log.Print("render failed")}
  default:http.NotFound(w,r)
  }
 })
}
func main(){
 if os.Getenv("AETHER_GATEWAY_MODE")=="fly"{
  origin,err:=parseGatewayOrigin(os.Getenv("AETHER_BACKEND_ORIGIN"),os.Getenv("FLY_APP_NAME"));if err!=nil{log.Fatal(err)}
  addr:=os.Getenv("COMMAND_CENTER_ADDR");if addr==""{addr=":8090"}
  s:=&http.Server{Addr:addr,Handler:newFlyGateway(origin),ReadHeaderTimeout:3*time.Second,ReadTimeout:8*time.Second,WriteTimeout:20*time.Second,IdleTimeout:30*time.Second,MaxHeaderBytes:8192}
  log.Fatal(s.ListenAndServe())
  return
 }
 c:=newCollector()
 c.refresh(context.Background())
 go func(){t:=time.NewTicker(15*time.Second);defer t.Stop();for range t.C{c.refresh(context.Background())}}()
 addr:=os.Getenv("COMMAND_CENTER_ADDR");if addr==""{addr=":8090"}
 s:=&http.Server{Addr:addr,Handler:withVisitors(c.handler()),ReadHeaderTimeout:3*time.Second,ReadTimeout:5*time.Second,WriteTimeout:8*time.Second,IdleTimeout:30*time.Second,MaxHeaderBytes:8192}
 log.Fatal(s.ListenAndServe())
}
