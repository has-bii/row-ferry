import { useAppForm } from "@/components/form"
import { Button } from "@/components/primitives/button"
import {
	Dialog,
	DialogClose,
	DialogContent,
	DialogDescription,
	DialogTitle,
} from "@/components/primitives/dialog"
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
	const form = useAppForm({
		defaultValues: { password: "", confirmPassword: "" } as SetPasswordUserInput,
		validators: {
			onChange: setPasswordUserInputSchema,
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
				<form.AppField
					name="password"
					children={(field) => (
						<field.PasswordField
							label="New password"
							description="8 to 64 characters."
							autoComplete="new-password"
						/>
					)}
				/>
				<form.AppField
					name="confirmPassword"
					children={(field) => (
						<field.PasswordField label="Confirm new password" autoComplete="new-password" />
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
					<form.SubmitButton label="Set password" />
				</div>
			</form>
		</form.AppForm>
	)
}
