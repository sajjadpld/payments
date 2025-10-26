//go:build !test

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/joho/godotenv"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const RequestTimeout = 600 * time.Second

var AuthorizeURL string
var KongBaseURL string
var Services []Service
var serviceName string
var cloudflareAuthToken string

const CfAuthCookieName = "CF_Authorization"

type Config struct {
	App  App
	Kong Kong
}
type Kong struct {
	APIBaseUrl             string
	SwaggerFilePath        string
	AuthorizeUrl           string
	CloudflareClientId     string
	CloudflareClientSecret string
}

type App struct {
	Name string
	Env  string
	URL  string
	Port string
}

var (
	once              sync.Once
	config            Config
	EnvironmentDevStr = "development"
)

func LoadConfig(envPath ...string) (config Config, err error) {
	if err := godotenv.Load(envPath...); err != nil {
		return Config{}, fmt.Errorf("error loading .env file: %v", err)
	}

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = EnvironmentDevStr
	}

	envFile := fmt.Sprintf(".env.%s", env)
	if err := godotenv.Overload(envFile); err != nil && !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("error loading %s file: %v", envFile, err)
	}

	var app App
	app.Name = os.Getenv("APP_NAME")
	app.Env = os.Getenv("APP_ENV")
	app.URL = os.Getenv("APP_URL")
	app.Port = os.Getenv("APP_PORT")

	var kong Kong
	kong.APIBaseUrl = os.Getenv("KONG_API_BASE_URL")
	kong.SwaggerFilePath = os.Getenv("KONG_SWAGGER_FILE_PATH")
	kong.AuthorizeUrl = os.Getenv("KONG_AUTHORIZE_URL")
	kong.CloudflareClientId = os.Getenv("KONG_CLOUDFLARE_CLIENT_ID")
	kong.CloudflareClientSecret = os.Getenv("KONG_CLOUDFLARE_CLIENT_SECRET")

	return Config{
		App:  app,
		Kong: kong,
	}, nil
}

func GetConfig(envPath ...string) Config {
	once.Do(func() {
		var err error
		config, err = LoadConfig(envPath...)
		if err != nil {
			panic(err)
		}
	})
	return config
}

func main() {
	fmt.Println("Starting...")

	conf := GetConfig()
	KongBaseURL = conf.Kong.APIBaseUrl
	AuthorizeURL = conf.Kong.AuthorizeUrl

	authPort, _ := strconv.Atoi(conf.App.Port)
	serviceName = conf.App.Name
	Services = []Service{
		{
			Name: serviceName,
			Host: conf.App.URL,
			Port: authPort,
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), RequestTimeout)
	defer cancel()

	cloudflareAuthToken = getCloudflareAuthorizationToken(conf.Kong.CloudflareClientId, conf.Kong.CloudflareClientSecret)

	kongServices, err := fetchKongServices(ctx)
	if err != nil {
		logErrorAndExit("Error fetching Kong services:", err)
	}
	var serviceID string
	for _, service := range kongServices.Data {
		if service.Name == serviceName {
			serviceID = service.ID
		}
	}

	kongRoutes, err := fetchKongRoutes(ctx, serviceID)
	if err != nil {
		logErrorAndExit("Error fetching Kong routes:", err)
	}

	if len(os.Args) > 1 {
		handleArgs(os.Args[1:], kongRoutes, ctx)
		return
	}

	data, err := os.ReadFile(conf.Kong.SwaggerFilePath)
	if err != nil {
		logErrorAndExit("Error reading swagger file:", err)
	}

	swaggerRoutes, err := parseSwaggerRoutes(data)
	if err != nil {
		logErrorAndExit("Error parsing swagger routes:", err)
	}

	newServices := filterNewServices(kongServices, Services)
	if processNewServicesErr := processNewServices(newServices, ctx); processNewServicesErr != nil {
		logErrorAndExit("Error process new services:", processNewServicesErr)
	}

	// fixme update/sync routes and plugins on Kong
	newRoutes := filterNewRoutes(swaggerRoutes, kongRoutes, kongServices)
	processNewRoutes(newRoutes, ctx)
	fmt.Println("===============================================")
	fmt.Println("========> Added routes successfully <==========")
	fmt.Println("===============================================")
}

func getCloudflareAuthorizationToken(clientId, clientSecret string) string {
	req, _ := http.NewRequest("GET", KongBaseURL, nil)
	req.Header.Set("CF-Access-Client-Id", clientId)
	req.Header.Set("CF-Access-Client-Secret", clientSecret)

	res, _ := http.DefaultClient.Do(req)

	cookies := res.Cookies()
	for _, c := range cookies {
		if c.Name == CfAuthCookieName {
			return c.Value
		}
	}

	panic("Cloudflare Authorization Token not found")
}

func filterNewServices(kongServices *ServicesResponse, swaggerServices []Service) []Service {
	if kongServices == nil {
		return swaggerServices
	}

	var result []Service

	for _, service := range swaggerServices {
		isNew := true
		for _, kongService := range kongServices.Data {
			if service.Name == kongService.Name {
				isNew = false
				break
			}
		}
		if isNew {
			result = append(result, service)
		}
	}

	return result
}

func processNewServices(services []Service, ctx context.Context) error {
	for _, service := range services {
		createdService, createKongServiceErr := createKongService(ctx, service)
		if createKongServiceErr != nil {
			fmt.Println("Error creating Kong service:", createKongServiceErr)
			return createKongServiceErr
		}

		if err := addCorsPlugin(ctx, createdService); err != nil {
			fmt.Println("Error adding request transformer plugin:", err)
			return err
		}
	}

	return nil
}

func logErrorAndExit(message string, err error) {
	fmt.Println(message, err)
	os.Exit(1)
}

func handleArgs(args []string, kongRoutes []Route, ctx context.Context) {
	for _, arg := range args {
		if arg == "--remove-all" {
			deleteKongRoutes(ctx, kongRoutes)
			fmt.Println("===============================================")
			fmt.Println("========> Deleted routes successfully <========")
			fmt.Println("===============================================")
		}
	}
}

func processNewRoutes(routes []Route, ctx context.Context) {
	for _, route := range routes {
		createdRoute, createKongRouteErr := createKongRoute(ctx, route)
		if createKongRouteErr != nil {
			fmt.Println("Error creating Kong route:", createKongRouteErr)
			return
		}
		fmt.Println("Route successfully created:", createdRoute.Name)

		if err := addRequestTransformerPlugin(ctx, createdRoute); err != nil {
			fmt.Println("Error adding request transformer plugin:", err)
			return
		}
		fmt.Println("Request transformer plugin successfully added:", createdRoute.Name)

		if route.AuthBearer {
			if err := addAuthorizePlugin(ctx, createdRoute); err != nil {
				fmt.Println("Error adding authorize plugin:", err)
				return
			}
			fmt.Println("Authorize plugin successfully added:", createdRoute.Name)
		}
	}
}

// Service represents a Kong service
type Service struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	Host string `json:"host,omitempty"`
	Port int    `json:"port,omitempty"`
}

// ServicesResponse represents a response from Kong for fetching services
type ServicesResponse struct {
	Data []Service `json:"data"`
}

// Route represents a Kong route
type Route struct {
	ID            string
	Name          string
	Method        string
	Path          string
	Service       Service
	Roles         []string
	Tags          []string
	RegexPriority int
	AuthBearer    bool
}

// Security represents security settings in Swagger
type Security struct {
	AuthBearer []string `json:"AuthBearer,omitempty"`
}

// Operation represents an operation in Swagger
type Operation struct {
	ID       *string    `json:"operationId,omitempty"`
	Tags     []string   `json:"tags,omitempty"`
	Security []Security `json:"security,omitempty"`
}

// Paths maps paths to their operations in Swagger
type Paths map[string]map[string]Operation

// API represents the Swagger API
type API struct {
	Paths Paths `json:"paths"`
}

func filterNewRoutes(swaggerRoutes, existingRoutes []Route, services *ServicesResponse) []Route {
	for i, kongRoute := range existingRoutes {
		for _, service := range services.Data {
			if kongRoute.Service.ID != "" && kongRoute.Service.ID == service.ID {
				existingRoutes[i].Service = service
			}
		}
	}

	var result []Route
	for _, route := range swaggerRoutes {
		var exists bool
		for _, kongRoute := range existingRoutes {
			if route.Service.Name == kongRoute.Service.Name && route.Name == kongRoute.Name {
				exists = true
				break
			}
		}
		if !exists {
			for _, service := range services.Data {
				if route.Service.Name != "" && route.Service.Name == service.Name {
					route.Service = service
				}
			}
			result = append(result, route)
		}
	}

	return result
}

func parseSwaggerRoutes(file []byte) ([]Route, error) {
	var api API
	if err := json.Unmarshal(file, &api); err != nil {
		return nil, fmt.Errorf("unmarshal error: %v", err)
	}

	routeMap := make(map[string]*Route)
	for path, methods := range api.Paths {
		for method, operation := range methods {
			if !isValidOperation(operation) {
				continue
			}

			var roles []string
			var isAuthBearer bool
			for _, security := range operation.Security {
				if security.AuthBearer != nil {
					isAuthBearer = true
					roles = append(roles, security.AuthBearer...)
				}
			}

			newRoute := &Route{
				Name: *operation.ID,
				Service: Service{
					Name: serviceName,
				},
				Method:        strings.ToUpper(method),
				Path:          path,
				Roles:         roles,
				Tags:          operation.Tags,
				AuthBearer:    isAuthBearer,
				RegexPriority: 10,
			}

			for existingRouteName, route := range routeMap {
				newRoutePath := strings.Split(newRoute.Path, "/")
				existingRoutePath := strings.Split(route.Path, "/")

				if isSubRoute(newRoutePath, existingRoutePath) {

					diffPath := len(newRoutePath) - len(existingRoutePath)

					if diffPath > 0 {
						newRoute.RegexPriority += 10

					} else if diffPath == 0 {

						if strings.HasPrefix(newRoutePath[len(newRoutePath)-1], "{") {
							routeMap[existingRouteName].RegexPriority += 10

						} else if strings.HasPrefix(existingRoutePath[len(existingRoutePath)-1], "{") {
							newRoute.RegexPriority += 10
						}

					} else {
						routeMap[existingRouteName].RegexPriority += 10
					}
				}
			}

			routeMap[newRoute.Name] = newRoute
		}
	}

	routes := make([]Route, 0, len(routeMap))
	for _, route := range routeMap {
		routes = append(routes, *route)
	}

	return routes, nil
}

func isSubRoute(parts1, parts2 []string) bool {
	if len(parts1) == 0 || len(parts2) == 0 {
		return false
	}

	minLen := len(parts1)
	if len(parts2) < minLen {
		minLen = len(parts2)
	}

	if len(parts1) == len(parts2) {
		minLen -= 1
	}

	for i := 0; i < minLen; i++ {
		if parts1[i] != parts2[i] {
			return false
		}
	}

	return true
}

func preparePath(path string) string {
	paramRegex := regexp.MustCompile(`{([^{}]+)}`)
	replacedPath := paramRegex.ReplaceAllStringFunc(path, func(match string) string {
		paramName := strings.Trim(match, "{}")
		return fmt.Sprintf("(?<%s>\\S+)", paramName)
	})
	return strings.Trim(replacedPath, "/")
}

func preparePluginPath(originalURL string) string {
	paramRegex := regexp.MustCompile(`{([^{}]+)}`)
	replacedURL := paramRegex.ReplaceAllStringFunc(originalURL, func(match string) string {
		paramName := strings.Trim(match, "{}")
		return fmt.Sprintf("$(uri_captures['%s'])", paramName)
	})
	return strings.Trim(replacedURL, "/")
}

func isValidOperation(operation Operation) bool {
	return operation.ID != nil
}

func fetchKongRoutes(ctx context.Context, serviceID string) ([]Route, error) {
	var allRoutes []Route
	next := "/routes"

	if serviceID != "" {
		next = "/services/" + serviceID + "/routes"
	}

	for next != "" {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, KongBaseURL+next, nil)
		if err != nil {
			return nil, fmt.Errorf("error creating request: %v", err)
		}

		req.AddCookie(&http.Cookie{Name: CfAuthCookieName, Value: cloudflareAuthToken})
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("error making request: %v", err)
		}

		defer func(Body io.ReadCloser) {
			if err = Body.Close(); err != nil {

			}
		}(resp.Body)
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("error reading body: %v", err)
		}

		var routesResponse struct {
			Data []struct {
				ID      string  `json:"id"`
				Name    string  `json:"name"`
				Service Service `json:"service"`
			} `json:"data"`
			Next string `json:"next"`
		}

		if err := json.Unmarshal(body, &routesResponse); err != nil {
			return nil, fmt.Errorf("error unmarshalling routes: %v", err)
		}

		for _, route := range routesResponse.Data {
			allRoutes = append(allRoutes, Route{
				ID:   route.ID,
				Name: route.Name,
				Service: Service{
					ID: route.Service.ID,
				},
			})
		}

		next = routesResponse.Next
		if next != "" && !strings.HasPrefix(next, "http") {
			next = strings.TrimPrefix(next, KongBaseURL)
		}
	}

	return allRoutes, nil
}

func fetchKongServices(ctx context.Context) (*ServicesResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, KongBaseURL+"/services", nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	req.AddCookie(&http.Cookie{Name: CfAuthCookieName, Value: cloudflareAuthToken})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %v", err)
	}

	defer func(Body io.ReadCloser) {
		if err = Body.Close(); err != nil {

		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error: received status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %v", err)
	}

	var servicesResponse ServicesResponse
	if unmarshalErr := json.Unmarshal(body, &servicesResponse); unmarshalErr != nil {
		return nil, fmt.Errorf("error unmarshalling response: %v", unmarshalErr)
	}

	return &servicesResponse, nil
}

func createKongService(ctx context.Context, service Service) (*Service, error) {
	url := fmt.Sprintf("%s/services", KongBaseURL)

	type request struct {
		Name string `json:"name"`
		Host string `json:"host"`
		Port int    `json:"port"`
	}

	payload := request{
		Name: service.Name,
		Host: service.Host,
		Port: service.Port,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("error marshalling payload: %v", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(jsonPayload)))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	req.AddCookie(&http.Cookie{Name: CfAuthCookieName, Value: cloudflareAuthToken})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %v", err)
	}

	defer func(Body io.ReadCloser) {
		if err = Body.Close(); err != nil {

		}
	}(resp.Body)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %v", err)
	}

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusConflict {
		return nil, fmt.Errorf("status code: %s - %s", resp.Status, body)
	}

	var createdRouteResponse struct {
		ID string `json:"id"`
	}
	if unmarshalErr := json.Unmarshal(body, &createdRouteResponse); unmarshalErr != nil {
		return nil, fmt.Errorf("error unmarshalling response: %v", unmarshalErr)
	}

	service.ID = createdRouteResponse.ID
	return &service, nil
}

func createKongRoute(ctx context.Context, route Route) (*Route, error) {
	url := fmt.Sprintf("%s/services/%s/routes", KongBaseURL, route.Service.Name)
	path := fmt.Sprintf("/%s", preparePath(route.Path))
	if strings.Contains(path, "S+)") {
		path = "~" + path
	}

	type request struct {
		Name          string   `json:"name"`
		Paths         []string `json:"paths"`
		Methods       []string `json:"methods"`
		Tags          []string `json:"tags"`
		RegexPriority int      `json:"regex_priority"`
	}

	payload := request{
		Name:          route.Name,
		Paths:         []string{path},
		Methods:       []string{route.Method, "OPTIONS"},
		Tags:          route.Tags,
		RegexPriority: route.RegexPriority,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("error marshalling payload: %v", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(jsonPayload)))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	req.AddCookie(&http.Cookie{Name: CfAuthCookieName, Value: cloudflareAuthToken})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %v", err)
	}

	defer func(Body io.ReadCloser) {
		if err = Body.Close(); err != nil {

		}
	}(resp.Body)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %v", err)
	}

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusConflict {
		return nil, fmt.Errorf("status code: %s - %s", resp.Status, body)
	}

	var createdRouteResponse struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &createdRouteResponse); err != nil {
		return nil, fmt.Errorf("error unmarshalling response: %v", err)
	}

	route.ID = createdRouteResponse.ID
	return &route, nil
}

func addRequestTransformerPlugin(ctx context.Context, route *Route) error {
	type Replace struct {
		URI string `json:"uri"`
	}
	type Config struct {
		Replace    Replace `json:"replace"`
		HTTPMethod string  `json:"http_method"`
	}

	type Route struct {
		ID string `json:"id"`
	}

	type request struct {
		Name   string `json:"name"`
		Config Config `json:"config"`
		Route  Route  `json:"route"`
	}
	payload := request{
		Name: "request-transformer",
		Config: Config{
			Replace: Replace{
				URI: fmt.Sprintf("/%s", preparePluginPath(route.Path)),
			},
			HTTPMethod: route.Method,
		},
		Route: Route{
			ID: route.ID,
		},
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error marshalling request transformer: %v", err)
	}

	url := KongBaseURL + "/plugins"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(data)))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	req.AddCookie(&http.Cookie{Name: CfAuthCookieName, Value: cloudflareAuthToken})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("error making request: %v", err)
	}

	defer func(Body io.ReadCloser) {
		if err = Body.Close(); err != nil {

		}
	}(resp.Body)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response body: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("status code: %s - %s", resp.Status, body)
	}

	return nil
}

func addAuthorizePlugin(ctx context.Context, route *Route) error {
	type Config struct {
		AuthorizeURL  string   `json:"authorize_url"`
		RequiredRoles []string `json:"required_roles"`
	}

	type Route struct {
		ID string `json:"id"`
	}

	type request struct {
		Name   string `json:"name"`
		Config Config `json:"config"`
		Route  Route  `json:"route"`
	}

	payload := request{
		Name: "ps-authorize",
		Config: Config{
			AuthorizeURL: AuthorizeURL,
			RequiredRoles: func() []string {
				if len(route.Roles) > 0 {
					return route.Roles
				}
				return []string{"NONE"}
			}(),
		},
		Route: Route{
			ID: route.ID,
		},
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error marshalling request transformer: %v", err)
	}

	url := KongBaseURL + "/plugins"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(data)))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	req.AddCookie(&http.Cookie{Name: CfAuthCookieName, Value: cloudflareAuthToken})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("error making request: %v", err)
	}

	defer func(Body io.ReadCloser) {
		if err = Body.Close(); err != nil {

		}
	}(resp.Body)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response body: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("status code: %s - %s", resp.Status, body)
	}

	return nil
}

func addCorsPlugin(ctx context.Context, service *Service) error {
	type Service struct {
		ID string `json:"id"`
	}

	type request struct {
		Name    string  `json:"name"`
		Service Service `json:"service"`
	}

	payload := request{
		Name: "cors",
		Service: Service{
			ID: service.ID,
		},
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("error marshalling request transformer: %v", err)
	}

	url := fmt.Sprintf("%s/services/%s/plugins", KongBaseURL, service.ID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(data)))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	req.AddCookie(&http.Cookie{Name: CfAuthCookieName, Value: cloudflareAuthToken})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("error making request: %v", err)
	}

	defer func(Body io.ReadCloser) {
		if err = Body.Close(); err != nil {

		}
	}(resp.Body)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response body: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("status code: %s - %s", resp.Status, body)
	}

	return nil
}

func deleteKongRoutes(ctx context.Context, routes []Route) {
	for _, route := range routes {
		url := KongBaseURL + "/routes/" + route.ID
		req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
		if err != nil {
			fmt.Printf("Failed to create request for route %s: %v\n", route.ID, err)
			return
		}

		req.AddCookie(&http.Cookie{Name: CfAuthCookieName, Value: cloudflareAuthToken})
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Printf("Failed to delete route %s: %v\n", route.ID, err)
			return
		}

		defer func(Body io.ReadCloser) {
			if err = Body.Close(); err != nil {

			}
		}(resp.Body)

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Printf("Failed to read response body for route %s: %v\n", route.ID, err)
			return
		}
		if resp.StatusCode != http.StatusNoContent {
			fmt.Printf("Failed to delete route %s, Status Code: %d, Body: %s\n", route.ID, resp.StatusCode, body)
		} else {
			fmt.Printf("Route deleted: %s\n", route.ID)
		}
	}
}
