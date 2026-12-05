import { useForm } from "@tanstack/react-form"
import { Alert, AlertDescription, AlertTitle } from "@/components/primitives/alert"
import { Button } from "@/components/primitives/button"
import { Field, FieldError, FieldLabel } from "@/components/primitives/field"
import { Input } from "@/components/primitives/input"
import { isApiError } from "@/lib/api-error"
import { useSignInMutation } from "../hooks/sign-in.mutation"
import { type SignInValues, signInSchema } from "../validations/sign-in.schema"

const fields = [
	{ name: "email", label: "Email", type: "email", autoComplete: "email" },
	{ name: "password", label: "Password", type: "password", autoComplete: "current-password" },
] as const

type FieldErrorValue = string | { message: string } | undefined

const errorText = (errors: FieldErrorValue[]) =>
	errors.map((error) => (typeof error === "string" ? error : error?.message)).find(Boolean)

const fieldDetails = (error: unknown) =>
	isApiError(error) ? fields.filter(({ name }) => error.details?.[name]) : []

const formLevelError = (error: Error | null) =>
	error && fieldDetails(error).length === 0 ? error : null

export function SignInForm() {
	const signIn = useSignInMutation()
	const form = useForm({
		defaultValues: { email: "", password: "" } satisfies SignInValues,
		validators: { onSubmit: signInSchema },
		onSubmit: async ({ value, formApi }) => {
			const details = await signIn.mutateAsync(value).then(
				() => undefined,
				(error: unknown) => (isApiError(error) ? error.details : undefined),
			)
			for (const { name } of fields) {
				formApi.setFieldMeta(name, (meta) => ({
					...meta,
					errorMap: { ...meta.errorMap, onServer: details?.[name] },
				}))
			}
		},
	})

	const alertError = formLevelError(signIn.error)

	return (
		<form
			noValidate
			className="flex flex-col gap-4"
			onSubmit={(event) => {
				event.preventDefault()
				void form.handleSubmit()
			}}
		>
			{alertError && (
				<Alert variant="destructive">
					<AlertTitle>
						{isApiError(alertError) ? alertError.title : "Something went wrong"}
					</AlertTitle>
					<AlertDescription>{alertError.message}</AlertDescription>
				</Alert>
			)}
			{fields.map(({ name, label, type, autoComplete }) => (
				<form.Field key={name} name={name}>
					{(field) => {
						const error = errorText(field.state.meta.errors)
						return (
							<Field className="max-w-none" invalid={error ? true : undefined}>
								<FieldLabel>{label}</FieldLabel>
								<Input
									className="max-w-none"
									name={field.name}
									type={type}
									autoComplete={autoComplete}
									value={field.state.value}
									onBlur={field.handleBlur}
									onChange={(event) => field.handleChange(event.currentTarget.value)}
								/>
								{error && <FieldError match>{error}</FieldError>}
							</Field>
						)
					}}
				</form.Field>
			))}
			<Button type="submit" className="min-h-9 w-full" loading={signIn.isPending}>
				Sign in
			</Button>
		</form>
	)
}
