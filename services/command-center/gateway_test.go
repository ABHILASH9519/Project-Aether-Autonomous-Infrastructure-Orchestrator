package main
import("net/http";"net/http/httptest";"net/url";"strings";"testing")
func TestFlyOffline(t *testing.T){
 h:=newFlyGateway(nil)
 for _,tc:=range []struct{method,path string;status int;contains string}{
  {"GET","/",200,"Live backend currently unavailable"},
  {"GET","/healthz",200,""},
  {"GET","/api/v1/status",503,"backend_unavailable"},
  {"GET","/kafka/",503,"backend unavailable"},
  {"POST","/argocd/api/v1/applications/aether-control-api/sync",403,""},
  {"GET","/kafka/api/clusters/aether/topics/aether.events.v1/messages",403,""},
 }{w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest(tc.method,tc.path,nil));if w.Code!=tc.status||!strings.Contains(w.Body.String(),tc.contains){t.Fatalf("%s %s: %d %s",tc.method,tc.path,w.Code,w.Body.String())}}
}
func TestFlyProxy(t *testing.T){
 u:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Cookie")!=""||r.Header.Get("Authorization")!=""{t.Error("forwarded private credential")}
  if r.URL.Path=="/jaeger/"{w.WriteHeader(530);return}
  w.Header().Set("Set-Cookie","secret=never")
  _,_=w.Write([]byte("real upstream "+r.URL.Path))
 }));defer u.Close()
 origin,_:=url.Parse(u.URL);h:=newFlyGateway(origin)
 for _,tc:=range []struct{path string;status int;body string}{
  {"/",200,"real upstream /"},{"/kafka/api/clusters",200,"real upstream /kafka/api/clusters"},{"/jaeger/",503,"backend unavailable"},
 }{r:=httptest.NewRequest("GET",tc.path,nil);r.Header.Set("Cookie","secret");r.Header.Set("Authorization","Bearer secret");w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=tc.status||!strings.Contains(w.Body.String(),tc.body)||w.Header().Get("Set-Cookie")!=""{t.Fatalf("%s: %d %s",tc.path,w.Code,w.Body.String())}}
}
func TestFlyOrigin(t *testing.T){
 for _,raw:=range []string{"http://example.org","https://user:secret@example.org","https://example.org/path","https://demo.fly.dev","https://example.org?x=y"}{if _,err:=parseGatewayOrigin(raw,"demo");err==nil{t.Fatalf("accepted %s",raw)}}
 if _,err:=parseGatewayOrigin("https://example.org","demo");err!=nil{t.Fatal(err)}
}
