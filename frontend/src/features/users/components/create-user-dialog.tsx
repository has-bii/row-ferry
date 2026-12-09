import { IconPlus } from "@tabler/icons-react"
import { useState } from "react"
import { toast } from "sonner"
import { useAppForm } from "@/components/form"
import { Button } from "@/components/primitives/button"
import {
	Dialog,
	DialogClose,
	DialogContent,
	DialogDescription,
	DialogTitle,
	DialogTrigger,
} from "@/components/primitives/dialog"
import { Icon } from "@/components/primitives/icon"
import { roleOptions } from "@/features/users/schema/user.schema"
import { isApiError } from "@/lib/api-error"
import { type CreateUserInput, createUserInputSchema, useCreateUser } from "../api/create-user"

const defaultValues: CreateUserInput = {
	name: "",
	email: "",
	role: "member",
	password: "",
	confirmPassword: "",
}

export function CreateUserDialog() {
	const [open, setOpen] = useState(false)

	const createUser = useCreateUser({
		mutationConfig: {
			onSuccess: (user) => {
				toast.success(`Created ${user.name}`)
				setOpen(false)
			},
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
	const form = useAppForm({
		defaultValues,
		validators: {
			onChange: createUserInputSchema,
			onSubmitAsync: async ({ value }) => {
				try {
					await mutation.mutateAsync({ data: value })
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
				className="flex flex-col gap-4"
				onSubmit={(e) => {
					e.preventDefault()
					form.handleSubmit()
				}}
			>
				<form.AlertForm />
				<form.AppField name="name" children={(field) => <field.TextField label="Name" />} />
				<form.AppField name="email" children={(field) => <field.TextField label="Email" />} />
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
				<form.AppField
					name="password"
					children={(field) => <field.PasswordField label="Password" autoComplete="new-password" />}
				/>
				<form.AppField
					name="confirmPassword"
					children={(field) => (
						<field.PasswordField label="Confirm password" autoComplete="new-password" />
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
					<form.SubmitButton label="Add user" />
				</div>
			</form>
		</form.AppForm>
	)
}
