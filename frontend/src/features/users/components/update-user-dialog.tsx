import { useSuspenseQuery } from "@tanstack/react-query"
import { Suspense } from "react"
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
import { Select, SelectContent, SelectItem, SelectTrigger } from "@/components/primitives/select"
import { roleOptions } from "@/features/users/schema/user.schema"
import { isApiError } from "@/lib/api-error"
import type { User } from "@/types/api"
import { getUserQueryOptions } from "../api/get-user"
import { type UpdateUserInput, updateUserInputSchema, useUpdateUser } from "../api/update-user"

type UpdateUserDialogProps = {
	user: User | null
	open: boolean
	onOpenChange: (open: boolean) => void
}

export function UpdateUserDialog({ user, open, onOpenChange }: UpdateUserDialogProps) {
	const mutation = useUpdateUser({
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
					<DialogTitle>Edit user</DialogTitle>
					<DialogDescription>Change this User's name and Role.</DialogDescription>
				</div>
				{user && (
					// TODO: add skeleton or loading state
					<Suspense>
						<UpdateUserForm userId={user.id} mutation={mutation} />
					</Suspense>
				)}
			</DialogContent>
		</Dialog>
	)
}

type UpdateUserFormProps = {
	userId: string
	mutation: ReturnType<typeof useUpdateUser>
}

function UpdateUserForm({ userId, mutation }: UpdateUserFormProps) {
	const { data: user } = useSuspenseQuery(getUserQueryOptions(userId))

	const saving = mutation.isPending

	const form = useAppForm({
		defaultValues: { name: user.name, role: user.role } as UpdateUserInput,
		validators: {
			onChange: updateUserInputSchema,
			onSubmitAsync: async ({ value }) => {
				try {
					await mutation.mutateAsync({ userId, data: value })
				} catch (e: unknown) {
					if (!isApiError(e)) return { form: { title: "Something went wrong", message: "Try again in a moment." }, fields: {} }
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
		</form.AppForm>
	)
}
