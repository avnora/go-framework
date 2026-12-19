package middlewares

import coremiddlewares "github.com/avnora/go-framework/core/middlewares"

var CORS = coremiddlewares.CORS
var Auth = coremiddlewares.AuthMiddleware
var CSRF = coremiddlewares.CSRF
var Idempotency = coremiddlewares.Idempotency
var RateLimit = coremiddlewares.RateLimit
var Role = coremiddlewares.Role
