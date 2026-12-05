import type { AnyFieldLikeMetaBase, Updater } from "@tanstack/react-form"
import { Alert, AlertDescription, AlertTitle } from "@/components/primitives/alert"
import { isApiError } from "@/lib/api-error"

type FieldErrorValue = string | { message: string } | undefined

type ServerFieldErrors = Partial<Record<string, string>>

export const errorText = (errors: FieldErrorValue[]) =>
	errors.map((error) => (typeof error === "string" ? error : error?.message)).find(Boolean)

export const serverFieldErrors = (error: unknown): ServerFieldErrors => {
	if (!isApiError(error)) return {}
	if (error.code === "email_taken") return { email: "This email is already taken." }
	return error.details ?? {}
}

export const formLevelError = (error: Error | null, fieldNames: readonly string[]) => {
	if (!error) return null
	const fields = serverFieldErrors(error)
	return fieldNames.some((name) => fields[name]) ? null : error
}

type FieldMetaSetter<Name extends string> = {
	setFieldMeta: (name: Name, updater: Updater<AnyFieldLikeMetaBase>) => void
}

export function showServerFieldErrors<Name extends string>(
	formApi: FieldMetaSetter<Name>,
	fieldNames: readonly Name[],
	error: unknown,
) {
	const fields = serverFieldErrors(error)
	for (const name of fieldNames) {
		formApi.setFieldMeta(name, (meta) => ({
			...meta,
			errorMap: { ...meta.errorMap, onServer: fields[name] },
		}))
	}
}

export function ServerErrorAlert({ error }: { error: Error | null }) {
	if (!error) return null
	return (
		<Alert variant="destructive">
			<AlertTitle>{isApiError(error) ? error.title : "Something went wrong"}</AlertTitle>
			<AlertDescription>{error.message}</AlertDescription>
		</Alert>
	)
}
