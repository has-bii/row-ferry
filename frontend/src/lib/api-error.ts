/** A failed API call: the backend's error envelope, or a client-side stand-in when no response arrived (status 0). */
export class ApiError extends Error {
	readonly status: number
	readonly code: string
	readonly title: string
	readonly details?: Record<string, string>

	constructor(fields: {
		status: number
		code: string
		title: string
		message: string
		details?: Record<string, string>
	}) {
		super(fields.message)
		this.name = "ApiError"
		this.status = fields.status
		this.code = fields.code
		this.title = fields.title
		this.details = fields.details
	}
}

export const isApiError = (error: unknown): error is ApiError => error instanceof ApiError
