import { Alert, AlertDescription, AlertTitle } from "@/components/primitives/alert"
import { useFormContext } from "."

type FormError = { title?: string; message: string }

const isFormError = (error: unknown): error is FormError =>
	typeof error === "object" && error !== null && "message" in error

export function AlertForm() {
	const form = useFormContext()

	return (
		<form.Subscribe
			selector={(state) => state.errorMap.onSubmit}
			children={(error) => {
				if (!isFormError(error)) return null
				return (
					<Alert variant="destructive">
						<AlertTitle>{error.title ?? "Something went wrong"}</AlertTitle>
						<AlertDescription>{error.message}</AlertDescription>
					</Alert>
				)
			}}
		/>
	)
}
