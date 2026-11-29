package main
import("net/http";"net/http/httptest";"strings";"testing";"io")
func TestVisitorAllowlist(t *testing.T){
 for _,tc:=range []struct{method,path string;allowed bool}{
  {"GET","/kafka/api/clusters",true},{"GET","/kafka/api/clusters/aether/topics",true},{"GET","/kafka/api/clusters/aether/topics/aether.events.v1/messages",false},{"POST","/kafka/api/clusters/aether/topics",false},
  {"GET","/grafana/api/dashboards/uid/aether-http",true},{"GET","/grafana/api/admin/users",false},{"POST","/grafana/api/ds/query",true},{"DELETE","/grafana/api/dashboards/uid/aether-http",false},
  {"GET","/argocd/api/v1/applications",true},{"POST","/argocd/api/v1/applications/aether-control-api/sync",false},{"GET","/argocd/api/v1/applications/aether-control-api/logs",false},{"GET","/jaeger/api/services",true},{"POST","/jaeger/api/traces",false},
 }{if got:=visitorAllowed(httptest.NewRequest(tc.method,tc.path,nil));got!=tc.allowed{t.Errorf("%s %s got %v",tc.method,tc.path,got)}}
}
func TestGrafanaQueryScope(t *testing.T){
 for _,tc:=range []struct{body string;ok bool}{
  {`{"queries":[{"datasource":{"uid":"aether-prometheus"},"expr":"sum(aether_http_requests_total)","maxDataPoints":100}]}`,true},
  {`{"queries":[{"datasource":{"uid":"other"},"expr":"aether_http_requests_total"}]}`,false},
  {`{"queries":[{"datasource":{"uid":"aether-prometheus"},"expr":"up"}]}`,false},
 }{if validGrafanaQuery(httptest.NewRequest("POST","/grafana/api/ds/query",strings.NewReader(tc.body)))!=tc.ok{t.Errorf("bad scope: %s",tc.body)}}
}

func TestArgoBasePath(t *testing.T){
 r:=&http.Response{StatusCode:200,Header:http.Header{"Content-Type":[]string{"text/html"}},Body:io.NopCloser(strings.NewReader(`<!doctype html><base href="/"><script src="main.js"></script>`))}
 if err:=rewriteArgoHTML(r);err!=nil{t.Fatal(err)}
 b,err:=io.ReadAll(r.Body);if err!=nil{t.Fatal(err)}
 if !strings.Contains(string(b),`<base href="/argocd/">`){t.Fatal(string(b))}
}
