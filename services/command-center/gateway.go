package main

import (
 "bytes"
 "fmt"
 "io"
 "net/http"
 "net/http/httputil"
 "net/url"
 "strings"
 "time"
)

const offlinePage = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>AETHER | Cloud portal</title><style>body{background:#0b1220;color:#e8effb;font:16px system-ui,sans-serif;margin:0}main{max-width:760px;margin:10vh auto;padding:24px}h1{font-size:36px}p{line-height:1.6;color:#b5c5da}a{color:#87b9f4}section{border:1px solid #293a50;background:#141f32;padding:20px;border-radius:12px}</style></head><body><main><p>PROJECT AETHER / AUTONOMOUS INFRASTRUCTURE ORCHESTRATOR</p><h1>Cloud visitor portal</h1><section><strong>Live backend currently unavailable</strong><p>The real EC2 infrastructure normally runs from 9 AM to 3 PM IST. The backend connection may also be undergoing maintenance or initial configuration. No live metrics are available at this time.</p><p>Native dashboards: Grafana, Kafka UI, Jaeger and Argo CD. They become accessible only when the connected backend is available and verified.</p><p><a href="/">Retry live portal</a> · <a href="https://github.com/ABHILASH9519/Project-Aether-Autonomous-Infrastructure-Orchestrator">GitHub repository</a></p></section></main></body></html>`

func parseGatewayOrigin(raw,app string)(*url.URL,error){
 if raw==""{return nil,nil}
 u,err:=url.Parse(raw)
 if err!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||(u.Path!=""&&u.Path!="/"){
  return nil,fmt.Errorf("AETHER_BACKEND_ORIGIN must be an HTTPS origin without credentials, query or path")
 }
 if app!=""&&strings.EqualFold(u.Hostname(),app+".fly.dev"){return nil,fmt.Errorf("gateway origin cannot point to its own Fly app")}
 u.Path=""
 return u,nil
}
func writeOffline(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Aether-Backend","unavailable")
 w.Header().Set("X-Content-Type-Options","nosniff")
 if r.URL.Path=="/"{
  w.Header().Set("Content-Type","text/html; charset=utf-8")
  w.Header().Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'")
  w.WriteHeader(200)
  if r.Method!="HEAD"{_,_=io.WriteString(w,offlinePage)}
  return
 }
 w.Header().Set("Retry-After","60")
 if r.URL.Path=="/api/v1/status"{
  w.Header().Set("Content-Type","application/json")
  w.WriteHeader(503)
  if r.Method!="HEAD"{_,_=io.WriteString(w,`{"status":"backend_unavailable"}`)}
  return
 }
 http.Error(w,"AETHER backend unavailable; return to the portal at /",503)
}
func gatewayAllowed(r *http.Request)bool{
 if r.URL.Path=="/"||r.URL.Path=="/api/v1/status"{return r.Method=="GET"||r.Method=="HEAD"}
 for _,p:=range []string{"/grafana","/kafka","/jaeger","/argocd"}{
  if r.URL.Path==p{return r.Method=="GET"||r.Method=="HEAD"}
 }
 return visitorAllowed(r)
}
func newFlyGateway(origin *url.URL)http.Handler{
 var proxy *httputil.ReverseProxy
 if origin!=nil{
  proxy=httputil.NewSingleHostReverseProxy(origin)
  director:=proxy.Director
  proxy.Director=func(r *http.Request){
   director(r)
   r.Host=origin.Host
   for _,h:=range []string{"Authorization","Cookie","X-Grafana-Org-Id","X-WEBAUTH-USER","X-Forwarded-User","X-Forwarded-Email","X-Forwarded-Host","X-Forwarded-Proto","Forwarded","X-Forwarded-For"}{r.Header.Del(h)}
   r.Header.Set("X-Forwarded-Proto","https")
  }
  tr:=http.DefaultTransport.(*http.Transport).Clone()
  tr.Proxy=nil;tr.ResponseHeaderTimeout=8*time.Second
  proxy.Transport=tr
  proxy.ErrorHandler=func(w http.ResponseWriter,r *http.Request,_ error){writeOffline(w,r)}
  proxy.ModifyResponse=func(resp *http.Response)error{
   resp.Header.Del("Set-Cookie")
   resp.Header.Set("Cache-Control","no-store")
   if resp.StatusCode>=500{
    resp.Body.Close()
    if resp.Request.URL.Path=="/"{
     resp.StatusCode=200;resp.Status="200 OK"
     resp.Body=io.NopCloser(strings.NewReader(offlinePage))
     resp.ContentLength=int64(len(offlinePage))
     resp.Header=make(http.Header)
     resp.Header.Set("Content-Type","text/html; charset=utf-8")
     resp.Header.Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'")
    }else{
     body:=[]byte("AETHER backend unavailable\n")
     contentType:="text/plain; charset=utf-8"
     if resp.Request.URL.Path=="/api/v1/status"{body=[]byte(`{"status":"backend_unavailable"}`);contentType="application/json"}
     resp.StatusCode=503;resp.Status="503 Service Unavailable"
     resp.Body=io.NopCloser(bytes.NewReader(body));resp.ContentLength=int64(len(body))
     resp.Header=make(http.Header);resp.Header.Set("Content-Type",contentType);resp.Header.Set("Retry-After","60")
    }
    resp.Header.Set("Cache-Control","no-store");resp.Header.Set("X-Aether-Backend","unavailable");resp.Header.Set("X-Content-Type-Options","nosniff")
    return nil
   }
   if loc:=resp.Header.Get("Location");loc!=""{
    u,err:=url.Parse(loc)
    if err!=nil{return fmt.Errorf("invalid upstream redirect")}
    if u.Host!=""{
     if !strings.EqualFold(u.Host,origin.Host){return fmt.Errorf("external upstream redirect denied")}
     u.Scheme="";u.Host="";resp.Header.Set("Location",u.String())
    }
   }
   return nil
  }
 }
 slots:=make(chan struct{},12)
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path=="/healthz"&&r.Method=="GET"{w.Header().Set("Cache-Control","no-store");w.WriteHeader(200);return}
  if !gatewayAllowed(r)||len(r.URL.RawQuery)>4096{http.Error(w,"not available in visitor view",403);return}
  if r.Method=="POST"&&!validGrafanaQuery(r){http.Error(w,"query not permitted",403);return}
  if proxy==nil{writeOffline(w,r);return}
  select{case slots<-struct{}{}:defer func(){<-slots}();default:http.Error(w,"busy",429);return}
  proxy.ServeHTTP(w,r)
 })
}
