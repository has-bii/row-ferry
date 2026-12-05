import { useForm } from "@tanstack/react-form"
import { Alert, AlertDescription, AlertTitle } from "@/components/primitives/alert"
import { Button } from "@/components/primitives/button"
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogTitle,
} from "@/components/primitives/dialog"
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/primitives/field"
import { Input } from "@/components/primitives/input"
import { isApiError } from "@/lib/api-error"
import type { User } from "../api/users.api"
import { useSetPasswordMutation } from "../hooks/set-password.mutation"
import { type SetPasswordValues, setPasswordSchema } from "../validations/set-password.schema"

type FieldErrorValue = string | { message: string } | undefined

const errorText = (errors: FieldErrorValue[]) =>
	errors.map((error) => (typeof error === "string" ? error : error?.message)).find(Boolean)

const formLevelError = (error: Error | null) =>
	error && !(isApiError(error) && error.details?.password) ? error : null

type SetPasswordDialogProps = {
	user: User
	open: boolean
	onOpenChange: (open: boolean) => void
}

export function SetPasswordDialog({ user, open, onOpenChange }: SetPasswordDialogProps) {
	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent>
				{open && <SetPasswordForm user={user} onDone={() => onOpenChange(false)} />}
			</DialogContent>
		</Dialog>
	)
}

function SetPasswordForm({ user, onDone }: { user: User; onDone: () => void }) {
	const setPassword = useSetPasswordMutation(user.id)
	const form = useForm({
		defaultValues: { password: "" } satisfies SetPasswordValues,
		validators: { onSubmit: setPasswordSchema },
		onSubmit: async ({ value, formApi }) => {
			const result = await setPassword.mutateAsync(value).then(
				() => ({ ok: true as const }),
				(error: unknown) => ({ ok: false as const, error }),
			)
			if (result.ok) {
				onDone()
				return
			}
			const detail = isApiError(result.error) ? result.error.details?.password : undefined
			formApi.setFieldMeta("password", (meta) => ({
				...meta,
				errorMap: { ...meta.errorMap, onServer: detail },
			}))
		},
	})

	const alertError = formLevelError(setPassword.error)
	const saving = setPassword.isPending

	return (
		<form
			noValidate
			className="flex flex-col gap-4"
			onSubmit={(event) => {
				event.preventDefault()
				void form.handleSubmit()
			}}
		>
			<div className="flex flex-col gap-2">
				<DialogTitle>Set password</DialogTitle>
				<DialogDescription>
					Set a new password for {user.name}. They stay signed in on their current Sessions.
				</DialogDescription>
			</div>
			{alertError && (
				<Alert variant="destructive">
					<AlertTitle>
						{isApiError(alertError) ? alertError.title : "Something went wrong"}
					</AlertTitle>
					<AlertDescription>{alertError.message}</AlertDescription>
				</Alert>
			)}
			<form.Field name="password">
				{(field) => {
					const error = errorText(field.state.meta.errors)
					return (
						<Field className="max-w-none" invalid={error ? true : undefined}>
							<FieldLabel>New password</FieldLabel>
							<Input
								className="max-w-none"
								name={field.name}
								type="password"
								autoComplete="new-password"
								disabled={saving}
								value={field.state.value}
								onBlur={field.handleBlur}
								onChange={(event) => field.handleChange(event.currentTarget.value)}
							/>
							{error ? (
								<FieldError match>{error}</FieldError>
							) : (
								<FieldDescription>8 to 64 characters.</FieldDescription>
							)}
						</Field>
					)
				}}
			</form.Field>
			<div className="flex justify-end gap-2">
				<Button variant="secondary" disabled={saving} onClick={onDone}>
					Cancel
				</Button>
				<Button type="submit" loading={saving}>
					Set password
				</Button>
			</div>
		</form>
	)
}
