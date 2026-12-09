import { useNavigate } from "@tanstack/react-router"
import { useAppForm } from "@/components/form"
import { toFormError } from "@/lib/api-error"
import { type SignInInput, signInInputSchema, useSignIn } from "../api/sign-in"

const defaultValues: SignInInput = { email: "", password: "" }

export function SignInForm() {
	const navigate = useNavigate()
	const signIn = useSignIn({
		mutationConfig: {
			onSuccess: () => navigate({ to: "/" }),
		},
	})

	const form = useAppForm({
		defaultValues,
		validators: {
			onChange: signInInputSchema,
			onSubmitAsync: async ({ value }) => {
				try {
					await signIn.mutateAsync({ data: value })
				} catch (e: unknown) {
					return toFormError(e)
				}
			},
		},
	})

	return (
		<form.AppForm>
			<form
				noValidate
				className="flex flex-col gap-4"
				onSubmit={(event) => {
					event.preventDefault()
					void form.handleSubmit()
				}}
			>
				<form.AlertForm />
				<form.AppField
					name="email"
					children={(field) => <field.TextField label="Email" type="email" autoComplete="email" />}
				/>
				<form.AppField
					name="password"
					children={(field) => (
						<field.PasswordField label="Password" autoComplete="current-password" />
					)}
				/>
				<form.SubmitButton label="Sign in" />
			</form>
		</form.AppForm>
	)
}
