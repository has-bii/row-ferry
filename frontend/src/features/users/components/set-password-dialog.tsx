import { useForm } from "@tanstack/react-form"
import { errorText } from "@/components/form/error-text"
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
import type { User } from "@/types/api"
import {
	type SetPasswordUserInput,
	setPasswordUserInputSchema,
	useSetPasswordUser,
} from "../api/set-password-user"
import { formLevelError, ServerErrorAlert, showServerFieldErrors } from "./form-errors"

const fieldNames = ["password"] as const

type SetPasswordDialogProps = {
	user: User | null
	open: boolean
	onOpenChange: (open: boolean) => void
}

export function SetPasswordDialog({ user, open, onOpenChange }: SetPasswordDialogProps) {
	const mutation = useSetPasswordUser({
		mutationConfig: {
			onSuccess: () => {
				onOpenChange(false)
			},
		},
	})
	const saving = mutation.isPending
	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				if (saving) return
				if (!next) mutation.reset()
				onOpenChange(next)
			}}
		>
			<DialogContent>
				<div className="flex flex-col gap-2">
					<DialogTitle>Set password</DialogTitle>
					<DialogDescription>
						Set a new password for {user?.name}. They stay signed in on their current Sessions.
					</DialogDescription>
				</div>
				{user && <SetPasswordForm userId={user.id} mutation={mutation} />}
			</DialogContent>
		</Dialog>
	)
}

type SetPasswordFormProps = {
	userId: string
	mutation: ReturnType<typeof useSetPasswordUser>
}

function SetPasswordForm({ userId, mutation }: SetPasswordFormProps) {
	const saving = mutation.isPending

	const form = useForm({
		defaultValues: { password: "" } as SetPasswordUserInput,
		validators: { onSubmit: setPasswordUserInputSchema },
		onSubmit: async ({ value, formApi }) => {
			try {
				await mutation.mutateAsync(
					{ userId: userId, data: value },
					{ onSuccess: () => formApi.reset() },
				)
			} catch (e: unknown) {
				showServerFieldErrors(formApi, fieldNames, e)
			}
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
			<ServerErrorAlert error={formLevelError(mutation.error, fieldNames)} />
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
