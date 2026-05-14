package gowbem

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	SchemeHttp        string        = "http"
	SchemeHttps       string        = "https"
	DefaultPortHttp   int           = 5988
	DefaultPortHttps  int           = 5989
	DefaultNamespace  string        = "root/cimv2"
	DefaultTimeout    time.Duration = 10 * time.Second
	DefaultRequestURI string        = "cimom"
)

type WBEMOption func(*WBEMConnection)

type WBEMConnection struct {
	scheme    string
	host      string
	port      int
	username  string
	password  string
	namespace string
	skipTLS   bool
	timeout   time.Duration
	reqURI    string
	proxy     string
	httpc     *http.Client
}

func NewWBEM(urlstr string, opts ...WBEMOption) (*WBEMConnection, error) {

	var wbem WBEMConnection
	err := wbem.parse(urlstr)
	if err != nil {
		return nil, err
	}

	for _, opt := range opts {
		opt(&wbem)
	}

	wbem.applyDefaults()

	err = wbem.connect()

	return &wbem, err
}

func (conn *WBEMConnection) Close() error {
	if conn.httpc != nil {
		conn.httpc.CloseIdleConnections()
	}
	return nil
}

func (conn *WBEMConnection) Dump() {
	fmt.Fprintf(os.Stdout, "Scheme:    %s\n", conn.scheme)
	fmt.Fprintf(os.Stdout, "Host:      %s\n", conn.host)
	fmt.Fprintf(os.Stdout, "Port:      %d\n", conn.port)
	fmt.Fprintf(os.Stdout, "Username:  %s\n", conn.username)
	fmt.Fprintf(os.Stdout, "Password:  %s\n", mask(conn.password)) // маскируем пароль
	fmt.Fprintf(os.Stdout, "Namespace: %s\n", conn.namespace)
	fmt.Fprintf(os.Stdout, "SkipTLS:   %v\n", conn.skipTLS)
	fmt.Fprintf(os.Stdout, "Timeout:   %v\n", conn.timeout)
	fmt.Fprintf(os.Stdout, "RequestURI:%s\n", conn.reqURI)
	fmt.Fprintf(os.Stdout, "Proxy:     %s\n", conn.proxy)
	// httpc не выводим, т.к. это сложная структура
}

// Функция для маскировки пароля
func mask(s string) string {
	if s == "" {
		return ""
	}
	return "********"
}
func (conn *WBEMConnection) connect() error {

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: conn.skipTLS},
	}

	t := DefaultTimeout
	if conn.timeout > 0 {
		t = conn.timeout
	}

	if strings.TrimSpace(conn.proxy) != "" {
		proxyURL, err := url.Parse(conn.proxy)
		if err != nil {
			return fmt.Errorf("failed to parse proxy URL: %v", err)
		}
		transport.Proxy = http.ProxyURL(proxyURL)
	}

	conn.httpc = &http.Client{
		Timeout:   t,
		Transport: transport,
	}

	return nil
}

func (conn *WBEMConnection) parse(urlstr string) error {
	res, err := url.Parse(urlstr)
	if nil != err {
		return err
	}
	host := strings.Split(res.Host, ":")
	for i, sub := range host {
		if 0 == i {
			conn.host = sub
		} else if 1 == i {
			conn.port, _ = strconv.Atoi(sub)
		}
	}
	conn.scheme = strings.ToLower(res.Scheme)
	if nil != res.User {
		conn.username = res.User.Username()
		conn.password, _ = res.User.Password()
	}
	if 0 != len(res.Path) {
		conn.namespace = string([]byte(res.Path)[1:])
	}
	if SchemeHttp != conn.scheme && SchemeHttps != conn.scheme {
		conn.scheme = SchemeHttp
	}

	return nil
}

func WithNamespace(ns string) WBEMOption {
	return func(conn *WBEMConnection) {
		conn.SetNamespace(ns)
	}
}

func WithSkipTLS(skip bool) WBEMOption {
	return func(conn *WBEMConnection) {
		conn.SetSkipTLS(skip)
	}
}

func WithTimeout(timeout time.Duration) WBEMOption {
	return func(conn *WBEMConnection) {
		conn.SetTimeout(timeout)
	}
}

func WithProxy(proxy string) WBEMOption {
	return func(conn *WBEMConnection) {
		conn.SetProxy(proxy)
	}
}

func WithPort(port int) WBEMOption {
	return func(conn *WBEMConnection) {
		conn.SetPort(port)
	}
}

// /cimom — это стандартный URI-путь для SFCB- и pywbem-совместимых WBEM-серверов.
// Он указывает серверу, куда направлять CIM-запросы .
// Его можно изменить при необходимости, например, для подключения к Windows (WinRM) — там используется /wsman.
func WithRequestURI(requri string) WBEMOption {
	return func(conn *WBEMConnection) {
		conn.SetRequestURI(requri)
	}
}

func WithBasicAuth(username, password string) WBEMOption {
	return func(conn *WBEMConnection) {
		conn.username = username
		conn.password = password
	}
}

func (conn *WBEMConnection) GetScheme() string {
	return conn.scheme
}

func (conn *WBEMConnection) GetHostAddr() string {
	return conn.host
}

func (conn *WBEMConnection) GetHostPort() int {
	return conn.port
}

func (conn *WBEMConnection) GetUserName() string {
	return conn.username
}

func (conn *WBEMConnection) GetPassword() string {
	return conn.password
}

func (conn *WBEMConnection) GetNamespace() string {
	return conn.namespace
}

func (conn *WBEMConnection) SetSkipTLS(skip bool) {
	conn.skipTLS = skip
}

func (conn *WBEMConnection) SetPort(port int) {
	conn.port = port
}

func (conn *WBEMConnection) SetNamespace(namespace string) {
	conn.namespace = namespace
}

// /cimom — это стандартный URI-путь для SFCB- и pywbem-совместимых WBEM-серверов.
// Он указывает серверу, куда направлять CIM-запросы .
// Его можно изменить при необходимости, например, для подключения к Windows (WinRM) — там используется /wsman.
func (conn *WBEMConnection) SetRequestURI(uri string) {
	conn.reqURI = uri
}

func (conn *WBEMConnection) SetTimeout(timeout time.Duration) {
	conn.timeout = timeout
}

func (conn *WBEMConnection) SetProxy(proxy string) {

}

func (conn *WBEMConnection) GetHttpTimeout() time.Duration {
	return conn.httpc.Timeout
}

func (conn *WBEMConnection) SetHttpTimeout(timeout time.Duration) {
	conn.httpc.Timeout = timeout
}

func defaultPortMap(scheme string) int {
	switch scheme {
	case "http":
		return DefaultPortHttp
	case "https":
		return DefaultPortHttps
	}
	return DefaultPortHttp
}

func (conn *WBEMConnection) applyDefaults() {
	if conn.scheme != SchemeHttps && conn.scheme != SchemeHttp {
		conn.scheme = SchemeHttp
	}

	if conn.port == 0 {
		conn.port = defaultPortMap(conn.scheme)
	}

	if conn.namespace == "" {
		conn.namespace = DefaultNamespace
	}

	if conn.reqURI == "" {
		conn.reqURI = DefaultRequestURI
	}

	if conn.timeout <= 0 {
		conn.timeout = DefaultTimeout
	}
}
