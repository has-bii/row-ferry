import { useAppForm } from "@/components/form"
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
import { isApiError } from "@/lib/api-error"
import type { User } from "@/types/api"
import {
	type SetPasswordUserInput,
	setPasswordUserInputSchema,
	useSetPasswordUser,
} from "../api/set-password-user"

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

	const form = useAppForm({
		defaultValues: { password: "" } as SetPasswordUserInput,
		validators: {
			onSubmit: setPasswordUserInputSchema,
			onSubmitAsync: async ({ value }) => {
				try {
					await mutation.mutateAsync({ userId, data: value })
				} catch (e: unknown) {
					if (!isApiError(e)) return { form: { message: "Something went wrong" }, fields: {} }
					return { form: { title: e.title, message: e.message }, fields: e.details ?? {} }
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
		</form.AppForm>
	)
}
