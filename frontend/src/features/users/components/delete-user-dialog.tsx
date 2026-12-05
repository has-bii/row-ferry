import {
	AlertDialog,
	AlertDialogActions,
	AlertDialogClose,
	AlertDialogContent,
	AlertDialogDescription,
	AlertDialogTitle,
} from "@/components/primitives/alert-dialog"
import { Button } from "@/components/primitives/button"
import type { User } from "../api/users.api"
import { useDeleteUserMutation } from "../hooks/delete-user.mutation"
import { ServerErrorAlert } from "./form-errors"

type DeleteUserDialogProps = {
	user: User
	open: boolean
	onOpenChange: (open: boolean) => void
}

export function DeleteUserDialog({ user, open, onOpenChange }: DeleteUserDialogProps) {
	const deleteUser = useDeleteUserMutation()
	const saving = deleteUser.isPending

	return (
		<AlertDialog
			open={open}
			onOpenChange={(next: boolean) => {
				if (saving) return
				if (!next) deleteUser.reset()
				onOpenChange(next)
			}}
		>
			<AlertDialogContent>
				<div className="flex flex-col gap-2">
					<AlertDialogTitle>Delete {user.name}?</AlertDialogTitle>
					<AlertDialogDescription>
						{user.name} ({user.email}) will be deleted and signed out everywhere: all their Sessions
						end. This cannot be undone.
					</AlertDialogDescription>
				</div>
				<ServerErrorAlert error={deleteUser.error} />
				<AlertDialogActions>
					<AlertDialogClose render={<Button type="button" variant="secondary" />} disabled={saving}>
						Cancel
					</AlertDialogClose>
					<Button
						variant="destructive"
						loading={saving}
						onClick={() => deleteUser.mutate(user.id, { onSuccess: () => onOpenChange(false) })}
					>
						Delete user
					</Button>
				</AlertDialogActions>
			</AlertDialogContent>
		</AlertDialog>
	)
}
