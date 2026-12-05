import { useForm } from "@tanstack/react-form"
import { Alert, AlertDescription, AlertTitle } from "@/components/primitives/alert"
import { Button, buttonVariants } from "@/components/primitives/button"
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
import { isApiError } from "@/lib/api-error"
import type { User } from "../api/users.api"
import { useUpdateUserMutation } from "../hooks/update-user.mutation"
import { type EditUserValues, editUserSchema } from "../validations/edit-user.schema"

const roles: { value: User["role"]; label: string }[] = [
	{ value: "admin", label: "Admin" },
	{ value: "member", label: "Member" },
]

const formFields = ["name", "role"] as const

type FieldErrorValue = string | { message: string } | undefined

const errorText = (errors: FieldErrorValue[]) =>
	errors.map((error) => (typeof error === "string" ? error : error?.message)).find(Boolean)

const formLevelError = (error: Error | null) =>
	error && !(isApiError(error) && formFields.some((name) => error.details?.[name])) ? error : null

type EditUserDialogProps = {
	user: User
	open: boolean
	onOpenChange: (open: boolean) => void
}

export function EditUserDialog({ user, open, onOpenChange }: EditUserDialogProps) {
	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent className="flex flex-col gap-4">
				<DialogTitle>Edit user</DialogTitle>
				<DialogDescription>Change this User's name and Role.</DialogDescription>
				<EditUserForm user={user} onSaved={() => onOpenChange(false)} />
			</DialogContent>
		</Dialog>
	)
}

function EditUserForm({ user, onSaved }: { user: User; onSaved: () => void }) {
	const update = useUpdateUserMutation()
	const form = useForm({
		defaultValues: { name: user.name, role: user.role } as EditUserValues,
		validators: { onSubmit: editUserSchema },
		onSubmit: async ({ value, formApi }) => {
			const details = await update
				.mutateAsync({ id: user.id, name: value.name.trim(), role: value.role })
				.then(
					() => {
						onSaved()
						return undefined
					},
					(error: unknown) => (isApiError(error) ? error.details : undefined),
				)
			for (const name of formFields) {
				formApi.setFieldMeta(name, (meta) => ({
					...meta,
					errorMap: { ...meta.errorMap, onServer: details?.[name] },
				}))
			}
		},
	})

	const saving = update.isPending
	const alertError = formLevelError(update.error)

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
			<form.Field name="name">
				{(field) => {
					const error = errorText(field.state.meta.errors)
					return (
						<Field className="max-w-none" invalid={error ? true : undefined} disabled={saving}>
							<FieldLabel>Name</FieldLabel>
							<Input
								className="max-w-none"
								name={field.name}
								autoComplete="off"
								disabled={saving}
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
				<Input className="max-w-none" value={user.email} disabled readOnly />
				<FieldDescription>Email can't be changed.</FieldDescription>
			</Field>
			<form.Field name="role">
				{(field) => {
					const error = errorText(field.state.meta.errors)
					return (
						<Field className="max-w-none" invalid={error ? true : undefined} disabled={saving}>
							<FieldLabel>Role</FieldLabel>
							<Select
								items={roles}
								value={field.state.value}
								disabled={saving}
								onValueChange={(role) => {
									if (role === "admin" || role === "member") field.handleChange(role)
								}}
							>
								<SelectTrigger className="max-w-none" />
								<SelectContent>
									{roles.map((role) => (
										<SelectItem key={role.value} value={role.value}>
											{role.label}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
							<FieldDescription>Admins can manage Users.</FieldDescription>
							{error && <FieldError match>{error}</FieldError>}
						</Field>
					)
				}}
			</form.Field>
			<div className="flex justify-end gap-2">
				<DialogClose disabled={saving} className={buttonVariants({ variant: "secondary" })}>
					Cancel
				</DialogClose>
				<Button type="submit" loading={saving}>
					Save
				</Button>
			</div>
		</form>
	)
}
