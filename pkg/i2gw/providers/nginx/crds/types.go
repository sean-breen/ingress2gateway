/*
Copyright The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package crds

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	Group   = "k8s.nginx.org"
	Version = "v1"

	VirtualServerKind       = "VirtualServer"
	VirtualServerRouteKind  = "VirtualServerRoute"
	TransportServerKind     = "TransportServer"
	GlobalConfigurationKind = "GlobalConfiguration"
	PolicyKind              = "Policy"

	TLSPassthroughListenerName     = "tls-passthrough"
	TLSPassthroughListenerProtocol = "TLS_PASSTHROUGH"
)

var (
	SchemeGroupVersion = schema.GroupVersion{Group: Group, Version: Version}

	VirtualServerGVK       = SchemeGroupVersion.WithKind(VirtualServerKind)
	VirtualServerRouteGVK  = SchemeGroupVersion.WithKind(VirtualServerRouteKind)
	TransportServerGVK     = SchemeGroupVersion.WithKind(TransportServerKind)
	GlobalConfigurationGVK = SchemeGroupVersion.WithKind(GlobalConfigurationKind)
	PolicyGVK              = SchemeGroupVersion.WithKind(PolicyKind)
)

// VirtualServer represents a k8s.nginx.org/v1 VirtualServer custom resource.
type VirtualServer struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              VirtualServerSpec `json:"spec"`
}

func (in *VirtualServer) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := *in
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	return &out
}

type VirtualServerSpec struct {
	IngressClass     string                 `json:"ingressClassName,omitempty"`
	Host             string                 `json:"host,omitempty"`
	Listener         *VirtualServerListener `json:"listener,omitempty"`
	TLS              *TLS                   `json:"tls,omitempty"`
	Gunzip           bool                   `json:"gunzip,omitempty"`
	HTTP2            *bool                  `json:"http2,omitempty"`
	Policies         []PolicyReference      `json:"policies,omitempty"`
	Upstreams        []Upstream             `json:"upstreams,omitempty"`
	Routes           []Route                `json:"routes,omitempty"`
	HTTPSnippets     string                 `json:"http-snippets,omitempty"`
	ServerSnippets   string                 `json:"server-snippets,omitempty"`
	AddHeaderInherit string                 `json:"add-header-inherit,omitempty"`
	Dos              string                 `json:"dos,omitempty"`
	ExternalDNS      ExternalDNS            `json:"externalDNS,omitempty"`
}

type VirtualServerListener struct {
	HTTP  string `json:"http,omitempty"`
	HTTPS string `json:"https,omitempty"`
}

type ExternalDNS struct {
	Enable bool `json:"enable,omitempty"`
}

type PolicyReference struct {
	Name      string `json:"name,omitempty"`
	Namespace string `json:"namespace,omitempty"`
}

type TLS struct {
	Secret      string       `json:"secret,omitempty"`
	Redirect    *TLSRedirect `json:"redirect,omitempty"`
	CertManager *CertManager `json:"cert-manager,omitempty"`
}

type TLSRedirect struct {
	Enable  bool   `json:"enable,omitempty"`
	Code    *int   `json:"code,omitempty"`
	BasedOn string `json:"basedOn,omitempty"`
}

type CertManager struct {
	ClusterIssuer string `json:"cluster-issuer,omitempty"`
	Issuer        string `json:"issuer,omitempty"`
	CommonName    string `json:"common-name,omitempty"`
}

type Upstream struct {
	Name                     string            `json:"name,omitempty"`
	Service                  string            `json:"service,omitempty"`
	Subselector              map[string]string `json:"subselector,omitempty"`
	Port                     uint16            `json:"port,omitempty"`
	LBMethod                 string            `json:"lb-method,omitempty"`
	FailTimeout              string            `json:"fail-timeout,omitempty"`
	MaxFails                 *int              `json:"max-fails,omitempty"`
	MaxConns                 *int              `json:"max-conns,omitempty"`
	Keepalive                *int              `json:"keepalive,omitempty"`
	ProxyHTTPVersion         string            `json:"proxy-http-version,omitempty"`
	ProxyConnectTimeout      string            `json:"connect-timeout,omitempty"`
	ProxyReadTimeout         string            `json:"read-timeout,omitempty"`
	ProxySendTimeout         string            `json:"send-timeout,omitempty"`
	ProxyNextUpstream        string            `json:"next-upstream,omitempty"`
	ProxyNextUpstreamTimeout string            `json:"next-upstream-timeout,omitempty"`
	ProxyNextUpstreamTries   int               `json:"next-upstream-tries,omitempty"`
	ProxyBuffering           *bool             `json:"buffering,omitempty"`
	ProxyBuffers             *UpstreamBuffers  `json:"buffers,omitempty"`
	ProxyBufferSize          string            `json:"buffer-size,omitempty"`
	ProxyBusyBuffersSize     string            `json:"busy-buffers-size,omitempty"`
	ClientMaxBodySize        string            `json:"client-max-body-size,omitempty"`
	ClientBodyBufferSize     string            `json:"client-body-buffer-size,omitempty"`
	TLS                      UpstreamTLS       `json:"tls,omitempty"`
	HealthCheck              *HealthCheck      `json:"healthCheck,omitempty"`
	SlowStart                string            `json:"slow-start,omitempty"`
	Queue                    *UpstreamQueue    `json:"queue,omitempty"`
	SessionCookie            *SessionCookie    `json:"sessionCookie,omitempty"`
	UseClusterIP             bool              `json:"use-cluster-ip,omitempty"`
	NTLM                     bool              `json:"ntlm,omitempty"`
	Type                     string            `json:"type,omitempty"`
	Backup                   string            `json:"backup,omitempty"`
	BackupPort               *uint16           `json:"backupPort,omitempty"`
}

type UpstreamBuffers struct {
	Number int    `json:"number,omitempty"`
	Size   string `json:"size,omitempty"`
}

type UpstreamTLS struct {
	Enable bool `json:"enable,omitempty"`
}

type HealthCheck struct {
	Enable bool `json:"enable,omitempty"`
}

type UpstreamQueue struct {
	Size    int    `json:"size,omitempty"`
	Timeout string `json:"timeout,omitempty"`
}

type SessionCookie struct {
	Enable   bool   `json:"enable,omitempty"`
	Name     string `json:"name,omitempty"`
	Path     string `json:"path,omitempty"`
	Expires  string `json:"expires,omitempty"`
	Domain   string `json:"domain,omitempty"`
	HTTPOnly bool   `json:"httpOnly,omitempty"`
	Secure   bool   `json:"secure,omitempty"`
	SameSite string `json:"samesite,omitempty"`
}

type Route struct {
	Path             string                `json:"path,omitempty"`
	Policies         []PolicyReference     `json:"policies,omitempty"`
	Route            string                `json:"route,omitempty"`
	RouteSelector    *metav1.LabelSelector `json:"routeSelector,omitempty"`
	Action           *Action               `json:"action,omitempty"`
	Splits           []Split               `json:"splits,omitempty"`
	Matches          []Match               `json:"matches,omitempty"`
	ErrorPages       []ErrorPage           `json:"errorPages,omitempty"`
	LocationSnippets string                `json:"location-snippets,omitempty"`
	Dos              string                `json:"dos,omitempty"`
}

type Action struct {
	Pass     string          `json:"pass,omitempty"`
	Redirect *ActionRedirect `json:"redirect,omitempty"`
	Return   *ActionReturn   `json:"return,omitempty"`
	Proxy    *ActionProxy    `json:"proxy,omitempty"`
}

type ActionRedirect struct {
	URL  string `json:"url,omitempty"`
	Code int    `json:"code,omitempty"`
}

type ActionReturn struct {
	Code    int      `json:"code,omitempty"`
	Type    string   `json:"type,omitempty"`
	Body    string   `json:"body,omitempty"`
	Headers []Header `json:"headers,omitempty"`
}

type ActionProxy struct {
	Upstream        string                `json:"upstream,omitempty"`
	RewritePath     string                `json:"rewritePath,omitempty"`
	RequestHeaders  *ProxyRequestHeaders  `json:"requestHeaders,omitempty"`
	ResponseHeaders *ProxyResponseHeaders `json:"responseHeaders,omitempty"`
}

type ProxyRequestHeaders struct {
	Pass *bool    `json:"pass,omitempty"`
	Set  []Header `json:"set,omitempty"`
}

type ProxyResponseHeaders struct {
	Hide   []string    `json:"hide,omitempty"`
	Pass   []string    `json:"pass,omitempty"`
	Ignore []string    `json:"ignore,omitempty"`
	Add    []AddHeader `json:"add,omitempty"`
}

type Header struct {
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
}

type AddHeader struct {
	Header `json:",inline"`
	Always bool `json:"always,omitempty"`
}

type Split struct {
	Weight int     `json:"weight,omitempty"`
	Action *Action `json:"action,omitempty"`
}

type Condition struct {
	Header   string `json:"header,omitempty"`
	Cookie   string `json:"cookie,omitempty"`
	Argument string `json:"argument,omitempty"`
	Variable string `json:"variable,omitempty"`
	Value    string `json:"value,omitempty"`
}

type Match struct {
	Conditions []Condition `json:"conditions,omitempty"`
	Action     *Action     `json:"action,omitempty"`
	Splits     []Split     `json:"splits,omitempty"`
}

type ErrorPage struct {
	Codes []int `json:"codes,omitempty"`
}

// VirtualServerRoute represents a k8s.nginx.org/v1 VirtualServerRoute custom resource.
type VirtualServerRoute struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              VirtualServerRouteSpec `json:"spec"`
}

func (in *VirtualServerRoute) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := *in
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	return &out
}

type VirtualServerRouteSpec struct {
	IngressClass string     `json:"ingressClassName,omitempty"`
	Host         string     `json:"host,omitempty"`
	Upstreams    []Upstream `json:"upstreams,omitempty"`
	Subroutes    []Route    `json:"subroutes,omitempty"`
}

// GlobalConfiguration represents a k8s.nginx.org/v1 GlobalConfiguration custom resource.
type GlobalConfiguration struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              GlobalConfigurationSpec `json:"spec"`
}

func (in *GlobalConfiguration) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := *in
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	return &out
}

type GlobalConfigurationSpec struct {
	Listeners []GlobalListener `json:"listeners,omitempty"`
}

type GlobalListener struct {
	Name     string `json:"name,omitempty"`
	Protocol string `json:"protocol,omitempty"`
	Port     int    `json:"port,omitempty"`
	IPv4     string `json:"ipv4,omitempty"`
	IPv6     string `json:"ipv6,omitempty"`
	Ssl      bool   `json:"ssl,omitempty"`
}

// TransportServer represents a k8s.nginx.org/v1 TransportServer custom resource.
type TransportServer struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              TransportServerSpec `json:"spec"`
}

func (in *TransportServer) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := *in
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	return &out
}

type TransportServerSpec struct {
	IngressClass       string                    `json:"ingressClassName,omitempty"`
	TLS                *TransportServerTLS       `json:"tls,omitempty"`
	Listener           TransportServerListener   `json:"listener,omitempty"`
	ServerSnippets     string                    `json:"serverSnippets,omitempty"`
	StreamSnippets     string                    `json:"streamSnippets,omitempty"`
	Host               string                    `json:"host,omitempty"`
	Upstreams          []TransportServerUpstream `json:"upstreams,omitempty"`
	UpstreamParameters *UpstreamParameters       `json:"upstreamParameters,omitempty"`
	SessionParameters  *SessionParameters        `json:"sessionParameters,omitempty"`
	Action             *TransportServerAction    `json:"action,omitempty"`
}

type TransportServerTLS struct {
	Secret string `json:"secret,omitempty"`
}

type TransportServerListener struct {
	Name     string `json:"name,omitempty"`
	Protocol string `json:"protocol,omitempty"`
}

type TransportServerUpstream struct {
	Name                string                      `json:"name,omitempty"`
	Service             string                      `json:"service,omitempty"`
	Port                int                         `json:"port,omitempty"`
	FailTimeout         string                      `json:"failTimeout,omitempty"`
	MaxFails            *int                        `json:"maxFails,omitempty"`
	MaxConns            *int                        `json:"maxConns,omitempty"`
	HealthCheck         *TransportServerHealthCheck `json:"healthCheck,omitempty"`
	LoadBalancingMethod string                      `json:"loadBalancingMethod,omitempty"`
	Backup              string                      `json:"backup,omitempty"`
	BackupPort          *uint16                     `json:"backupPort,omitempty"`
}

type TransportServerHealthCheck struct {
	Enabled bool `json:"enable,omitempty"`
}

type UpstreamParameters struct {
	UDPRequests         *int   `json:"udpRequests,omitempty"`
	UDPResponses        *int   `json:"udpResponses,omitempty"`
	ConnectTimeout      string `json:"connectTimeout,omitempty"`
	NextUpstream        bool   `json:"nextUpstream,omitempty"`
	NextUpstreamTimeout string `json:"nextUpstreamTimeout,omitempty"`
	NextUpstreamTries   int    `json:"nextUpstreamTries,omitempty"`
}

type SessionParameters struct {
	Timeout string `json:"timeout,omitempty"`
}

type TransportServerAction struct {
	Pass string `json:"pass,omitempty"`
}

// Policy represents a k8s.nginx.org/v1 Policy custom resource.
type Policy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              PolicySpec `json:"spec"`
}

func (in *Policy) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := *in
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	return &out
}

type PolicySpec struct {
	IngressClass    string           `json:"ingressClassName,omitempty"`
	AccessControl   *AccessControl   `json:"accessControl,omitempty"`
	RateLimit       *RateLimit       `json:"rateLimit,omitempty"`
	ConnectionLimit *ConnectionLimit `json:"connectionLimit,omitempty"`
	JWTAuth         *JWTAuth         `json:"jwt,omitempty"`
	BasicAuth       *BasicAuth       `json:"basicAuth,omitempty"`
	IngressMTLS     *IngressMTLS     `json:"ingressMTLS,omitempty"`
	EgressMTLS      *EgressMTLS      `json:"egressMTLS,omitempty"`
	OIDC            *OIDC            `json:"oidc,omitempty"`
	OIDCNative      *OIDCNative      `json:"oidcNative,omitempty"`
	WAF             *WAF             `json:"waf,omitempty"`
	APIKey          *APIKey          `json:"apiKey,omitempty"`
	Cache           *Cache           `json:"cache,omitempty"`
	CORS            *CORS            `json:"cors,omitempty"`
	ExternalAuth    *ExternalAuth    `json:"externalAuth,omitempty"`
	HSTS            *HSTS            `json:"hsts,omitempty"`
}

type RateLimit struct {
	Rate       string              `json:"rate,omitempty"`
	Key        string              `json:"key,omitempty"`
	Delay      *int                `json:"delay,omitempty"`
	NoDelay    *bool               `json:"noDelay,omitempty"`
	Burst      *int                `json:"burst,omitempty"`
	ZoneSize   string              `json:"zoneSize,omitempty"`
	DryRun     *bool               `json:"dryRun,omitempty"`
	LogLevel   string              `json:"logLevel,omitempty"`
	RejectCode *int                `json:"rejectCode,omitempty"`
	Scale      bool                `json:"scale,omitempty"`
	Condition  *RateLimitCondition `json:"condition,omitempty"`
}

type RateLimitCondition struct {
	Default bool `json:"default,omitempty"`
}

type ConnectionLimit struct {
	Connections int    `json:"connections,omitempty"`
	Key         string `json:"key,omitempty"`
	ZoneSize    string `json:"zoneSize,omitempty"`
	RejectCode  *int   `json:"rejectCode,omitempty"`
	LogLevel    string `json:"logLevel,omitempty"`
	DryRun      bool   `json:"dryRun,omitempty"`
	Scale       bool   `json:"scale,omitempty"`
}

type JWTAuth struct {
	Realm             string `json:"realm,omitempty"`
	Secret            string `json:"secret,omitempty"`
	Token             string `json:"token,omitempty"`
	JwksURI           string `json:"jwksURI,omitempty"`
	KeyCache          string `json:"keyCache,omitempty"`
	SNIEnabled        bool   `json:"sniEnabled,omitempty"`
	SNIName           string `json:"sniName,omitempty"`
	SSLVerify         bool   `json:"sslVerify,omitempty"`
	TrustedCertSecret string `json:"trustedCertSecret,omitempty"`
	SSLVerifyDepth    *int   `json:"sslVerifyDepth,omitempty"`
}

type BasicAuth struct {
	Realm  string `json:"realm,omitempty"`
	Secret string `json:"secret,omitempty"`
}

type OIDC struct {
	AuthEndpoint          string   `json:"authEndpoint,omitempty"`
	TokenEndpoint         string   `json:"tokenEndpoint,omitempty"`
	JWKSURI               string   `json:"jwksURI,omitempty"`
	ClientID              string   `json:"clientID,omitempty"`
	ClientSecret          string   `json:"clientSecret,omitempty"` //nolint:gosec // K8s Secret name reference
	Scope                 string   `json:"scope,omitempty"`
	RedirectURI           string   `json:"redirectURI,omitempty"`
	EndSessionEndpoint    string   `json:"endSessionEndpoint,omitempty"`
	PostLogoutRedirectURI string   `json:"postLogoutRedirectURI,omitempty"`
	AuthExtraArgs         []string `json:"authExtraArgs,omitempty"`
	AccessTokenEnable     bool     `json:"accessTokenEnable,omitempty"`
	PKCEEnable            bool     `json:"pkceEnable,omitempty"`
	SSLVerify             bool     `json:"sslVerify,omitempty"`
	TrustedCertSecret     string   `json:"trustedCertSecret,omitempty"`
}

type OIDCNative struct {
	Issuer                string `json:"issuer,omitempty"`
	ClientID              string `json:"clientID,omitempty"`
	ClientSecret          string `json:"clientSecret,omitempty"` //nolint:gosec // K8s Secret name reference
	ConfigURL             string `json:"configURL,omitempty"`
	Scope                 string `json:"scope,omitempty"`
	RedirectURI           string `json:"redirectURI,omitempty"`
	CookieName            string `json:"cookieName,omitempty"`
	ExtraAuthArgs         string `json:"extraAuthArgs,omitempty"`
	FrontChannelLogoutURI string `json:"frontChannelLogoutURI,omitempty"`
	PKCE                  *bool  `json:"pkce,omitempty"`
	LogoutURI             string `json:"logoutURI,omitempty"`
	PostLogoutURI         string `json:"postLogoutURI,omitempty"`
	LogoutTokenHint       *bool  `json:"logoutTokenHint,omitempty"`
	SessionTimeout        string `json:"sessionTimeout,omitempty"`
	SSLVerify             *bool  `json:"sslVerify,omitempty"`
	TrustedCertSecret     string `json:"trustedCertSecret,omitempty"`
}

type WAF struct {
	Enable       bool             `json:"enable,omitempty"`
	ApPolicy     string           `json:"apPolicy,omitempty"`
	ApBundle     string           `json:"apBundle,omitempty"`
	SecurityLog  *WAFSecurityLog  `json:"securityLog,omitempty"`
	SecurityLogs []WAFSecurityLog `json:"securityLogs,omitempty"`
}

type WAFSecurityLog struct {
	Enable    bool   `json:"enable,omitempty"`
	ApLogConf string `json:"apLogConf,omitempty"`
	LogDest   string `json:"logDest,omitempty"`
}

type APIKey struct {
	SuppliedIn   *SuppliedIn `json:"suppliedIn,omitempty"`
	ClientSecret string      `json:"clientSecret,omitempty"` //nolint:gosec // K8s Secret name reference
}

type SuppliedIn struct {
	Header []string `json:"header,omitempty"`
	Query  []string `json:"query,omitempty"`
}

type Cache struct {
	CacheZoneName string `json:"cacheZoneName,omitempty"`
	CacheZoneSize string `json:"cacheZoneSize,omitempty"`
	Time          string `json:"time,omitempty"`
}

type AccessControl struct {
	Allow []string `json:"allow,omitempty"`
	Deny  []string `json:"deny,omitempty"`
}

type IngressMTLS struct {
	ClientCertSecret string `json:"clientCertSecret,omitempty"`
	CrlFileName      string `json:"crlFileName,omitempty"`
	VerifyClient     string `json:"verifyClient,omitempty"`
	VerifyDepth      *int   `json:"verifyDepth,omitempty"`
}

type EgressMTLS struct {
	TLSSecret         string `json:"tlsSecret,omitempty"`
	VerifyServer      bool   `json:"verifyServer,omitempty"`
	VerifyDepth       *int   `json:"verifyDepth,omitempty"`
	Protocols         string `json:"protocols,omitempty"`
	SessionReuse      *bool  `json:"sessionReuse,omitempty"`
	Ciphers           string `json:"ciphers,omitempty"`
	TrustedCertSecret string `json:"trustedCertSecret,omitempty"`
	ServerName        bool   `json:"serverName,omitempty"`
	SSLName           string `json:"sslName,omitempty"`
}

type CORS struct {
	AllowOrigin      []string `json:"allowOrigin,omitempty"`
	AllowMethods     []string `json:"allowMethods,omitempty"`
	AllowHeaders     []string `json:"allowHeaders,omitempty"`
	AllowCredentials *bool    `json:"allowCredentials,omitempty"`
	ExposeHeaders    []string `json:"exposeHeaders,omitempty"`
	MaxAge           *int     `json:"maxAge,omitempty"`
}

type ExternalAuth struct {
	AuthURI                    string   `json:"authURI,omitempty"`
	AuthServiceName            string   `json:"authServiceName,omitempty"`
	AuthServicePorts           []int    `json:"authServicePorts,omitempty"`
	AuthSigninURI              string   `json:"authSigninURI,omitempty"`
	AuthSnippets               string   `json:"authSnippets,omitempty"`
	AuthSigninRedirectBasePath string   `json:"authSigninRedirectBasePath,omitempty"`
	SSLEnabled                 bool     `json:"sslEnabled,omitempty"`
	SSLVerify                  bool     `json:"sslVerify,omitempty"`
	SSLVerifyDepth             *int     `json:"sslVerifyDepth,omitempty"`
	TrustedCertSecret          string   `json:"trustedCertSecret,omitempty"`
	SNIName                    string   `json:"sniName,omitempty"`
	AuthResponseHeaders        []string `json:"authResponseHeaders,omitempty"`
}

type HSTS struct {
	MaxAge            *int `json:"maxAge,omitempty"`
	IncludeSubDomains bool `json:"includeSubDomains,omitempty"`
	BehindProxy       bool `json:"behindProxy,omitempty"`
	Preload           bool `json:"preload,omitempty"`
}
