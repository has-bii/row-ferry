import { HttpResponse, http } from "msw"
import { setupServer } from "msw/node"

const API_ORIGIN = "http://api.test"
const APP_ORIGIN = window.location.origin

const corsHeaders = {
	"Access-Control-Allow-Origin": APP_ORIGIN,
	"Access-Control-Allow-Credentials": "true",
	"Access-Control-Allow-Headers": "Content-Type",
	"Access-Control-Allow-Methods": "GET, POST, PUT, PATCH, DELETE",
}

const preflight = http.options(
	`${API_ORIGIN}/*`,
	() => new HttpResponse(null, { status: 204, headers: corsHeaders }),
)

export const server = setupServer(preflight)

export const apiUrl = (path: string) => `${API_ORIGIN}/api${path}`

export const envelope = (data: unknown, status = 200) =>
	HttpResponse.json({ data }, { status, headers: corsHeaders })

export const errorEnvelope = (error: {
	status: number
	code: string
	title: string
	message: string
	details?: Record<string, string>
}) => HttpResponse.json({ error }, { status: error.status, headers: corsHeaders })

export const signedInUser = {
	id: "0b6f8f9e-3f0a-4c55-9c8f-6a1d2c3b4e5f",
	email: "ada@example.com",
	name: "Ada Lovelace",
	role: "admin",
	createdAt: "2026-01-01T00:00:00Z",
}

export const meReturnsUser = () => http.get(apiUrl("/auth/me"), () => envelope(signedInUser))

export const meReturnsUnauthorized = () =>
	http.get(apiUrl("/auth/me"), () =>
		errorEnvelope({
			status: 401,
			code: "unauthenticated",
			title: "Sign in required",
			message: "Sign in to continue.",
		}),
	)
