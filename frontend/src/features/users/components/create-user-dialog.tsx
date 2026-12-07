import { IconPlus } from "@tabler/icons-react"
import { useForm } from "@tanstack/react-form"
import { useState } from "react"
import { toast } from "sonner"
import { Button } from "@/components/primitives/button"
import {
	Dialog,
	DialogClose,
	DialogContent,
	DialogDescription,
	DialogTitle,
	DialogTrigger,
} from "@/components/primitives/dialog"
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/primitives/field"
import { Icon } from "@/components/primitives/icon"
import { Input } from "@/components/primitives/input"
import { Select, SelectContent, SelectItem, SelectTrigger } from "@/components/primitives/select"
import { useCreateUserMutation } from "../hooks/create-user.mutation"
import { type CreateUserValues, createUserSchema } from "../validations/create-user.schema"
import { roleOptions } from "../validations/user.schema"
import { errorText, formLevelError, ServerErrorAlert, showServerFieldErrors } from "./form-errors"

const textFields = [
	{ name: "name", label: "Name", type: "text", autoComplete: "off" },
	{ name: "email", label: "Email", type: "email", autoComplete: "off" },
] as const

const fieldNames = ["name", "email", "role", "password"] as const

const defaultValues: CreateUserValues = { name: "", email: "", role: "member", password: "" }

export function CreateUserDialog() {
	const [open, setOpen] = useState(false)
	const createUser = useCreateUserMutation()
	const saving = createUser.isPending

	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				if (saving) return
				if (!next) createUser.reset()
				setOpen(next)
			}}
		>
			<DialogTrigger render={<Button />}>
				<Icon icon={IconPlus} />
				Add user
			</DialogTrigger>
			<DialogContent>
				<div className="flex flex-col gap-2">
					<DialogTitle>Add user</DialogTitle>
					<DialogDescription>
						They sign in to RowFerry with this email and password.
					</DialogDescription>
				</div>
				<CreateUserForm createUser={createUser} onDone={() => setOpen(false)} />
			</DialogContent>
		</Dialog>
	)
}

function CreateUserForm({
	createUser,
	onDone,
}: {
	createUser: ReturnType<typeof useCreateUserMutation>
	onDone: () => void
}) {
	const saving = createUser.isPending
	const form = useForm({
		defaultValues,
		validators: { onSubmit: createUserSchema },
		onSubmit: async ({ value, formApi }) => {
			const error = await createUser.mutateAsync(value).then(
				(user) => {
					toast.success(`Created ${user.name}`)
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
			<ServerErrorAlert error={formLevelError(createUser.error, fieldNames)} />
			{textFields.map(({ name, label, type, autoComplete }) => (
				<form.Field key={name} name={name}>
					{(field) => {
						const error = errorText(field.state.meta.errors)
						return (
							<Field className="max-w-none" disabled={saving} invalid={error ? true : undefined}>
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
			<form.Field name="password">
				{(field) => {
					const error = errorText(field.state.meta.errors)
					return (
						<Field className="max-w-none" disabled={saving} invalid={error ? true : undefined}>
							<FieldLabel>Password</FieldLabel>
							<Input
								className="max-w-none"
								name={field.name}
								type="password"
								autoComplete="new-password"
								value={field.state.value}
								onBlur={field.handleBlur}
								onChange={(event) => field.handleChange(event.currentTarget.value)}
							/>
							{error && <FieldError match>{error}</FieldError>}
						</Field>
					)
				}}
			</form.Field>
			<div className="flex justify-end gap-2">
				<DialogClose render={<Button type="button" variant="secondary" />} disabled={saving}>
					Cancel
				</DialogClose>
				<Button type="submit" loading={saving}>
					Add user
				</Button>
			</div>
		</form>
	)
}
