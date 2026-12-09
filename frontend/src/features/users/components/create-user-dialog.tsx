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
import { roleOptions } from "@/features/users/schema/user.schema"
import { type CreateUserInput, createUserInputSchema, useCreateUser } from "../api/create-user"
import { errorText, formLevelError, ServerErrorAlert, showServerFieldErrors } from "./form-errors"

const textFields = [
	{ name: "name", label: "Name", type: "text", autoComplete: "off" },
	{ name: "email", label: "Email", type: "email", autoComplete: "off" },
] as const

const fieldNames = ["name", "email", "role", "password"] as const

const defaultValues: CreateUserInput = { name: "", email: "", role: "member", password: "" }

export function CreateUserDialog() {
	const [open, setOpen] = useState(false)

	const createUser = useCreateUser({
		mutationConfig: {
			onSuccess: () => setOpen(false),
		},
	})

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
				<CreateUserForm mutation={createUser} />
			</DialogContent>
		</Dialog>
	)
}

type CreateUserFormProps = {
	mutation: ReturnType<typeof useCreateUser>
}

function CreateUserForm({ mutation }: CreateUserFormProps) {
	const saving = mutation.isPending
	const form = useForm({
		defaultValues,
		validators: { onChange: createUserInputSchema },
		onSubmit: async ({ value, formApi }) => {
			try {
				await mutation.mutateAsync(
					{ data: value },
					{ onSuccess: (user) => toast.success(`Created ${user.name}`) },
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
				form.handleSubmit()
			}}
		>
			<ServerErrorAlert error={formLevelError(mutation.error, fieldNames)} />
			{textFields.map(({ name, label, type, autoComplete }) => (
				<form.Field
					key={name}
					name={name}
					children={(field) => {
						const isInvalid = field.state.meta.isTouched && !field.state.meta.isValid
						return (
							<Field className="max-w-none" disabled={saving} invalid={isInvalid}>
								<FieldLabel htmlFor={field.name}>{label}</FieldLabel>
								<Input
									id={field.name}
									name={field.name}
									type={type}
									className="max-w-none"
									autoComplete={autoComplete}
									value={field.state.value}
									onBlur={field.handleBlur}
									onChange={(e) => field.handleChange(e.target.value)}
								/>
								{isInvalid && <FieldError match children={errorText(field.state.meta.errors)} />}
							</Field>
						)
					}}
				/>
			))}
			<form.Field name="role">
				{(field) => {
					const isInvalid = field.state.meta.isTouched && !field.state.meta.isValid
					return (
						<Field className="max-w-none" disabled={saving} invalid={isInvalid}>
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
							{isInvalid ? (
								<FieldError match children={errorText(field.state.meta.errors)} />
							) : (
								<FieldDescription>Admins can manage Users.</FieldDescription>
							)}
						</Field>
					)
				}}
			</form.Field>
			<form.Field name="password">
				{(field) => {
					const isInvalid = field.state.meta.isTouched && !field.state.meta.isValid
					return (
						<Field className="max-w-none" disabled={saving} invalid={isInvalid}>
							<FieldLabel>Password</FieldLabel>
							<Input
								className="max-w-none"
								name={field.name}
								type="password"
								autoComplete="off"
								value={field.state.value}
								onBlur={field.handleBlur}
								onChange={(e) => field.handleChange(e.target.value)}
							/>
							{isInvalid && <FieldError match children={errorText(field.state.meta.errors)} />}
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
