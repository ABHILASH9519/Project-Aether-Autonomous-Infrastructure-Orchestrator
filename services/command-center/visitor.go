package main

import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/http/httputil"
 "net/url"
 "regexp"
 "strings"
 "time"
)

// Only fixed internal origins and selected read-only endpoints are reachable.
// Native dashboard UIs are not general-purpose reverse proxies.
var kafkaMetadata=regexp.MustCompile(`^/kafka/api/clusters/aether/(topics|brokers|consumer-groups)(/[A-Za-z0-9_.-]+)?(/(partitions|offsets))?/?$`)
var jaegerAPI=regexp.MustCompile(`^/jaeger/api/(services|traces|traces/[a-fA-F0-9]{16,32}|services/[A-Za-z0-9_.-]+/operations|dependencies)$`)
var grafanaAPI=regexp.MustCompile(`^/api/(frontend/settings|user|user/preferences|org|health|datasources|datasources/uid/aether-prometheus|dashboards/uid/aether-http|search|annotations|live/ws|plugins/prometheus/settings)$`)

func visitorAllowed(r *http.Request)bool{
 if r.URL.RawPath!="" || strings.Contains(r.URL.Path,"..") || strings.Contains(r.URL.Path,"//"){return false}
 path:=r.URL.Path
 read:=r.Method==http.MethodGet||r.Method==http.MethodHead
 switch {
 case strings.HasPrefix(path,"/grafana/"):
  p:=strings.TrimPrefix(path,"/grafana")
  if r.Method==http.MethodPost{return p=="/api/ds/query"}
  if !read{return false}
  if strings.HasPrefix(p,"/api/"){return grafanaAPI.MatchString(p)}
  return p=="/"||strings.HasPrefix(p,"/d/aether-http/")||strings.HasPrefix(p,"/public/")
 case strings.HasPrefix(path,"/jaeger/"):
  if !read{return false}
  if strings.HasPrefix(path,"/jaeger/api/"){return jaegerAPI.MatchString(path)}
  return true
 case strings.HasPrefix(path,"/argocd/"):
  if !read{return false}
  if strings.HasPrefix(path,"/argocd/api/"){
   switch path{
   case "/argocd/api/version","/argocd/api/v1/settings","/argocd/api/v1/session/userinfo","/argocd/api/v1/applications","/argocd/api/v1/applications/aether-control-api","/argocd/api/v1/applications/aether-control-api/resource-tree","/argocd/api/v1/applications/aether-control-api/managed-resources","/argocd/api/v1/projects/aether-lab":return true
   default:return false
   }
  }
  return true
 case strings.HasPrefix(path,"/kafka/"):
  if !read{return false}
  if strings.HasPrefix(path,"/kafka/api/"){
   return path=="/kafka/api/clusters"||path=="/kafka/api/authorization"||kafkaMetadata.MatchString(path)
  }
  return true
 }
 return false
}

func validGrafanaQuery(r *http.Request)bool{
 body,err:=io.ReadAll(io.LimitReader(r.Body,65537));if err!=nil||len(body)>65536{return false}
 r.Body.Close()
 var request struct { Queries []struct { Datasource struct{UID string}; Expr string; MaxDataPoints int } }
 if json.Unmarshal(body,&request)!=nil||len(request.Queries)==0||len(request.Queries)>12{return false}
 for _,q:=range request.Queries{
  if q.Datasource.UID!="aether-prometheus"||len(q.Expr)>1000||!strings.Contains(q.Expr,"aether_")||q.MaxDataPoints>2000{return false}
 }
 r.Body=io.NopCloser(bytes.NewReader(body));r.ContentLength=int64(len(body))
 return true
}

func visitorProxy(target,prefix string,strip bool)*httputil.ReverseProxy{
 u,_:=url.Parse(target)
 p:=httputil.NewSingleHostReverseProxy(u)
 original:=p.Director
 p.Director=func(r *http.Request){
  original(r)
  if strip{r.URL.Path=strings.TrimPrefix(r.URL.Path,prefix)}
  if prefix=="/argocd" && (r.URL.Path=="/argocd/applications" || strings.HasPrefix(r.URL.Path,"/argocd/applications/")){r.URL.Path="/argocd/";r.URL.RawPath=""}
  if prefix=="/argocd"{r.Header.Del("Accept-Encoding")}
  r.Host=u.Host
  for _,h:=range []string{"Authorization","Cookie","X-Grafana-Org-Id","X-WEBAUTH-USER","X-Forwarded-User","X-Forwarded-Email","X-Forwarded-Host","X-Forwarded-Proto"}{r.Header.Del(h)}
  r.Header.Set("X-Forwarded-Proto","https")
 }
 tr:=http.DefaultTransport.(*http.Transport).Clone()
 tr.Proxy=nil;tr.ResponseHeaderTimeout=8*time.Second
 p.Transport=tr
 p.ModifyResponse=func(r *http.Response)error{
  r.Header.Del("Set-Cookie")
  if prefix=="/argocd" && strings.Contains(r.Header.Get("Content-Type"),"text/html") && r.StatusCode==http.StatusOK {
   return rewriteArgoHTML(r)
  }
  return nil
 }
 return p
}

// Argo CD's observed index response used <base href="/"> even with
// server.rootpath configured. Preserve its native SPA but root asset and
// navigation URLs at the visitor prefix. Upstream gzip is transparently
// decoded by the transport after removing the incoming Accept-Encoding.
func rewriteArgoHTML(r *http.Response)error{
 body,err:=io.ReadAll(io.LimitReader(r.Body,2*1024*1024+1))
 r.Body.Close()
 if err!=nil{return err}
 if len(body)>2*1024*1024{return fmt.Errorf("Argo CD index too large")}
 body=bytes.ReplaceAll(body,[]byte(`<base href="/">`),[]byte(`<base href="/argocd/">`))
 r.Body=io.NopCloser(bytes.NewReader(body))
 r.ContentLength=int64(len(body))
 r.Header.Del("Content-Length")
 r.Header.Del("ETag")
 return nil
}

func withVisitors(next http.Handler)http.Handler{
 proxies:=map[string]*httputil.ReverseProxy{
  "/grafana":visitorProxy("http://grafana:3000","/grafana",true),
  "/jaeger":visitorProxy("http://jaeger:16686","/jaeger",false),
  "/kafka":visitorProxy("http://aether-kafka-ui:8080","/kafka",false),
  "/argocd":visitorProxy("http://aether-gitops-host:8094","/argocd",false),
 }
 slots:=make(chan struct{},8)
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  for prefix,p:=range proxies{
   if r.URL.Path==prefix{
    if r.Method!="GET"&&r.Method!="HEAD"{http.Error(w,"method not allowed",405);return}
    http.Redirect(w,r,prefix+"/",302);return
   }
   if !strings.HasPrefix(r.URL.Path,prefix+"/"){continue}
   if !visitorAllowed(r){http.Error(w,"not available in visitor view",403);return}
   if r.Method=="POST"&&!validGrafanaQuery(r){http.Error(w,"query not permitted",403);return}
   if len(r.URL.RawQuery)>4096{http.Error(w,"query too large",400);return}
   select{case slots<-struct{}{}:defer func(){<-slots}();default:http.Error(w,"busy",429);return}
   p.ServeHTTP(w,r);return
  }
  next.ServeHTTP(w,r)
 })
}
