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
import { type CreateUserInput, createUserInputSchema, useCreateUser } from "../api/create-user"
import { formLevelError, ServerErrorAlert, showServerFieldErrors } from "./form-errors"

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
	const form = useAppForm({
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
		<form.AppForm>
			<form
				className="flex flex-col gap-4"
				onSubmit={(e) => {
					e.preventDefault()
					form.handleSubmit()
				}}
			>
				<ServerErrorAlert error={formLevelError(mutation.error, fieldNames)} />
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
					children={(field) => <field.PasswordField label="Password" autoComplete="off" />}
				/>
				<div className="flex justify-end gap-2">
					<DialogClose render={<Button type="button" variant="secondary" />} disabled={saving}>
						Cancel
					</DialogClose>
					<Button type="submit" loading={saving}>
						Add user
					</Button>
				</div>
			</form>
		</form.AppForm>
	)
}
