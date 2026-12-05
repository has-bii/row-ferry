import { useForm } from "@tanstack/react-form"
import { Button } from "@/components/primitives/button"
import {
	Dialog,
	DialogClose,
	DialogContent,
	DialogDescription,
	DialogTitle,
} from "@/components/primitives/dialog"
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/primitives/field"
import { Input } from "@/components/primitives/input"
import type { User } from "../api/users.api"
import { useSetPasswordMutation } from "../hooks/set-password.mutation"
import { type SetPasswordValues, setPasswordSchema } from "../validations/set-password.schema"
import { errorText, formLevelError, ServerErrorAlert, showServerFieldErrors } from "./form-errors"

const fieldNames = ["password"] as const

const defaultValues: SetPasswordValues = { password: "" }

type SetPasswordDialogProps = {
	user: User
	open: boolean
	onOpenChange: (open: boolean) => void
}

export function SetPasswordDialog({ user, open, onOpenChange }: SetPasswordDialogProps) {
	const setPassword = useSetPasswordMutation(user.id)
	const saving = setPassword.isPending
	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				if (saving) return
				if (!next) setPassword.reset()
				onOpenChange(next)
			}}
		>
			<DialogContent>
				<div className="flex flex-col gap-2">
					<DialogTitle>Set password</DialogTitle>
					<DialogDescription>
						Set a new password for {user.name}. They stay signed in on their current Sessions.
					</DialogDescription>
				</div>
				<SetPasswordForm setPassword={setPassword} onDone={() => onOpenChange(false)} />
			</DialogContent>
		</Dialog>
	)
}

function SetPasswordForm({
	setPassword,
	onDone,
}: {
	setPassword: ReturnType<typeof useSetPasswordMutation>
	onDone: () => void
}) {
	const saving = setPassword.isPending
	const form = useForm({
		defaultValues,
		validators: { onSubmit: setPasswordSchema },
		onSubmit: async ({ value, formApi }) => {
			const error = await setPassword.mutateAsync(value).then(
				() => {
					onDone()
					return null
				},
				(error: unknown) => error,
			)
			showServerFieldErrors(formApi, fieldNames, error)
		},
	})

	return (
		<form
			noValidate
			className="flex flex-col gap-4"
			onSubmit={(event) => {
				event.preventDefault()
				void form.handleSubmit()
			}}
		>
			<ServerErrorAlert error={formLevelError(setPassword.error, fieldNames)} />
			<form.Field name="password">
				{(field) => {
					const error = errorText(field.state.meta.errors)
					return (
						<Field className="max-w-none" disabled={saving} invalid={error ? true : undefined}>
							<FieldLabel>New password</FieldLabel>
							<Input
								className="max-w-none"
								name={field.name}
								type="password"
								autoComplete="new-password"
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
				<DialogClose render={<Button type="button" variant="secondary" />} disabled={saving}>
					Cancel
				</DialogClose>
				<Button type="submit" loading={saving}>
					Set password
				</Button>
			</div>
		</form>
	)
}
