package main

import(
 "context"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)
func TestLiveSnapshot(t *testing.T){
 upstream:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path{
  case "/ready":w.WriteHeader(200)
  case "/down":w.WriteHeader(503)
  case "/api/v1/query":fmt.Fprintf(w,`{"status":"success","data":{"resultType":"vector","result":[{"value":[%d,"12.5"]}]}}`,time.Now().Unix())
  default:http.NotFound(w,r)
  }
 }))
 defer upstream.Close()
 c:=newCollector();c.checks=[]check{{"API",upstream.URL+"/ready","live"},{"Down",upstream.URL+"/down","live"}};c.metrics=[]metric{{"Pending","test",""}};c.prometheus=upstream.URL
 c.refresh(context.Background())
 s:=c.read();if !s.Services[0].OK||s.Services[1].OK||s.Metrics[0].Value!="12.50"{t.Fatalf("snapshot=%+v",s)}
 h:=c.handler()
 for _,tc:=range []struct{method,path string;code int}{{"GET","/",200},{"GET","/api/v1/status",200},{"GET","/healthz",200},{"POST","/",405},{"GET","/admin",404}}{
  w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest(tc.method,tc.path,nil))
  if w.Code!=tc.code{t.Fatalf("%s %s: %d",tc.method,tc.path,w.Code)}
  if tc.path=="/"&&tc.method=="GET"&&!strings.Contains(w.Body.String(),"12.50"){t.Fatal("render omitted real value")}
 }
}
func TestUnavailableMetric(t *testing.T){
 u:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){fmt.Fprint(w,`{"status":"success","data":{"resultType":"vector","result":[]}}`)}));defer u.Close()
 c:=newCollector();c.prometheus=u.URL
 m:=c.query(context.Background(),metric{"Pending","test",""})
 if m.OK||m.Value!="No current data"{t.Fatal(m)}
}
