import { useSuspenseQuery } from "@tanstack/react-query"
import { Suspense } from "react"
import { useAppForm } from "@/components/form"
import { Button } from "@/components/primitives/button"
import {
	Dialog,
	DialogClose,
	DialogContent,
	DialogDescription,
	DialogTitle,
} from "@/components/primitives/dialog"
import { Field, FieldDescription, FieldLabel } from "@/components/primitives/field"
import { Input } from "@/components/primitives/input"
import { toFormError } from "@/lib/api-error"
import type { User } from "@/types/api"
import { getUserQueryOptions } from "../api/get-user"
import { type UpdateUserInput, updateUserInputSchema, useUpdateUser } from "../api/update-user"
import { roleOptions } from "../schema/user.schema"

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

	const form = useAppForm({
		defaultValues: { name: user.name, role: user.role } as UpdateUserInput,
		validators: {
			onChange: updateUserInputSchema,
			onSubmitAsync: async ({ value }) => {
				try {
					await mutation.mutateAsync({ userId, data: value })
				} catch (e: unknown) {
					return toFormError(e)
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
				<form.AppField
					name="name"
					children={(field) => <field.TextField label="Name" autoComplete="off" />}
				/>
				<Field className="max-w-none" disabled>
					<FieldLabel>Email</FieldLabel>
					<Input className="max-w-none" value={user.email} readOnly />
					<FieldDescription>Email can't be changed.</FieldDescription>
				</Field>
				<form.AppField
					name="role"
					children={(field) => (
						<field.SelectField
							label="Role"
							items={roleOptions}
							description="Admins can manage Users."
						/>
					)}
				/>
				<div className="flex justify-end gap-2">
					<form.Subscribe
						selector={(state) => state.isSubmitting}
						children={(isSubmitting) => (
							<DialogClose
								render={<Button type="button" variant="secondary" />}
								disabled={isSubmitting}
							>
								Cancel
							</DialogClose>
						)}
					/>
					<form.SubmitButton label="Save" />
				</div>
			</form>
		</form.AppForm>
	)
}
