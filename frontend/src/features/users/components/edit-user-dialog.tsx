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
import { Select, SelectContent, SelectItem, SelectTrigger } from "@/components/primitives/select"
import type { User } from "../api/users.api"
import { useUpdateUserMutation } from "../hooks/update-user.mutation"
import { type EditUserValues, editUserSchema } from "../validations/edit-user.schema"
import { roleOptions } from "../validations/user.schema"
import { errorText, formLevelError, ServerErrorAlert, showServerFieldErrors } from "./form-errors"

const fieldNames = ["name", "role"] as const

type EditUserDialogProps = {
	user: User
	open: boolean
	onOpenChange: (open: boolean) => void
}

export function EditUserDialog({ user, open, onOpenChange }: EditUserDialogProps) {
	const update = useUpdateUserMutation(user.id)
	const saving = update.isPending
	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				if (saving) return
				if (!next) update.reset()
				onOpenChange(next)
			}}
		>
			<DialogContent>
				<div className="flex flex-col gap-2">
					<DialogTitle>Edit user</DialogTitle>
					<DialogDescription>Change this User's name and Role.</DialogDescription>
				</div>
				<EditUserForm user={user} update={update} onDone={() => onOpenChange(false)} />
			</DialogContent>
		</Dialog>
	)
}

function EditUserForm({
	user,
	update,
	onDone,
}: {
	user: User
	update: ReturnType<typeof useUpdateUserMutation>
	onDone: () => void
}) {
	const saving = update.isPending
	const form = useForm({
		defaultValues: { name: user.name, role: user.role } as EditUserValues,
		validators: { onSubmit: editUserSchema },
		onSubmit: async ({ value, formApi }) => {
			const error = await update.mutateAsync({ name: value.name.trim(), role: value.role }).then(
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
			<ServerErrorAlert error={formLevelError(update.error, fieldNames)} />
			<form.Field name="name">
				{(field) => {
					const error = errorText(field.state.meta.errors)
					return (
						<Field className="max-w-none" disabled={saving} invalid={error ? true : undefined}>
							<FieldLabel>Name</FieldLabel>
							<Input
								className="max-w-none"
								name={field.name}
								autoComplete="off"
								value={field.state.value}
								onBlur={field.handleBlur}
								onChange={(event) => field.handleChange(event.currentTarget.value)}
							/>
							{error && <FieldError match>{error}</FieldError>}
						</Field>
					)
				}}
			</form.Field>
			<Field className="max-w-none" disabled>
				<FieldLabel>Email</FieldLabel>
				<Input className="max-w-none" value={user.email} readOnly />
				<FieldDescription>Email can't be changed.</FieldDescription>
			</Field>
			<form.Field name="role">
				{(field) => {
					const error = errorText(field.state.meta.errors)
					return (
						<Field className="max-w-none" disabled={saving} invalid={error ? true : undefined}>
							<FieldLabel>Role</FieldLabel>
							<Select
								items={roleOptions}
								value={field.state.value}
								disabled={saving}
								onValueChange={(value) => value && field.handleChange(value)}
							>
								<SelectTrigger className="max-w-none" />
								<SelectContent>
									{roleOptions.map((role) => (
										<SelectItem key={role.value} value={role.value}>
											{role.label}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
							{error ? (
								<FieldError match>{error}</FieldError>
							) : (
								<FieldDescription>Admins can manage Users.</FieldDescription>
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
					Save
				</Button>
			</div>
		</form>
	)
}
