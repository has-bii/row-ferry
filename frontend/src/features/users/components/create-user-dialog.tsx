import { IconPlus } from "@tabler/icons-react"
import { useForm } from "@tanstack/react-form"
import { useState } from "react"
import { toast } from "sonner"
import { Alert, AlertDescription, AlertTitle } from "@/components/primitives/alert"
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
import { Input } from "@/components/primitives/input"
import { Select, SelectContent, SelectItem, SelectTrigger } from "@/components/primitives/select"
import { isApiError } from "@/lib/api-error"
import { useCreateUserMutation } from "../hooks/create-user.mutation"
import { type CreateUserValues, createUserSchema } from "../validations/create-user.schema"

const textFields = [
	{ name: "name", label: "Name", type: "text", autoComplete: "off" },
	{ name: "email", label: "Email", type: "email", autoComplete: "off" },
] as const

const fieldNames = ["name", "email", "role", "password"] as const

const roles = [
	{ value: "member", label: "Member" },
	{ value: "admin", label: "Admin" },
] satisfies { value: CreateUserValues["role"]; label: string }[]

const defaultValues: CreateUserValues = { name: "", email: "", role: "member", password: "" }

type FieldErrorValue = string | { message: string } | undefined

const errorText = (errors: FieldErrorValue[]) =>
	errors.map((error) => (typeof error === "string" ? error : error?.message)).find(Boolean)

const serverFieldErrors = (error: unknown): Partial<Record<string, string>> => {
	if (!isApiError(error)) return {}
	if (error.code === "email_taken") return { email: "This email is already taken." }
	return error.details ?? {}
}

const formLevelError = (error: Error | null) => {
	if (!error) return null
	const fields = serverFieldErrors(error)
	return fieldNames.some((name) => fields[name]) ? null : error
}

export function CreateUserDialog() {
	const [open, setOpen] = useState(false)
	const createUser = useCreateUserMutation()
	const form = useForm({
		defaultValues,
		validators: { onSubmit: createUserSchema },
		onSubmit: async ({ value, formApi }) => {
			const fields = await createUser
				.mutateAsync(value)
				.then((user): Partial<Record<string, string>> => {
					toast.success(`Created ${user.name}`)
					setOpen(false)
					return {}
				}, serverFieldErrors)
			for (const name of fieldNames) {
				formApi.setFieldMeta(name, (meta) => ({
					...meta,
					errorMap: { ...meta.errorMap, onServer: fields[name] },
				}))
			}
		},
	})

	const saving = createUser.isPending
	const alertError = formLevelError(createUser.error)

	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				setOpen(next)
				if (next) {
					form.reset()
					createUser.reset()
				}
			}}
		>
			<DialogTrigger render={<Button />}>
				<IconPlus size={16} stroke={2.25} aria-hidden />
				Add user
			</DialogTrigger>
			<DialogContent>
				<div className="flex flex-col gap-2">
					<DialogTitle>Add user</DialogTitle>
					<DialogDescription>
						They sign in to RowFerry with this email and password.
					</DialogDescription>
				</div>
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
					{textFields.map(({ name, label, type, autoComplete }) => (
						<form.Field key={name} name={name}>
							{(field) => {
								const error = errorText(field.state.meta.errors)
								return (
									<Field
										className="max-w-none"
										disabled={saving}
										invalid={error ? true : undefined}
									>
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
										items={roles}
										value={field.state.value}
										disabled={saving}
										onValueChange={(value) => value && field.handleChange(value)}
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
					<div className="flex justify-end gap-2 pt-2">
						<DialogClose render={<Button variant="ghost" />} disabled={saving}>
							Cancel
						</DialogClose>
						<Button type="submit" loading={saving}>
							Add user
						</Button>
					</div>
				</form>
			</DialogContent>
		</Dialog>
	)
}
