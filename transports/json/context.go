package transports

import "context"

type BaseContext interface {
	GetParameter(key string) string
	GetQueryParameter(key string) string
	ParseBody(target interface{}) error
	GetHTTPMethod() string
	GetHeader(key string) string
	Context() context.Context
}

type AreaSectionSecurityContext interface {
	BaseContext
	GetEntityID() string
}
