import { Alert, AlertDescription, AlertTitle } from "@/components/primitives/alert"
import {
	AlertDialog,
	AlertDialogActions,
	AlertDialogClose,
	AlertDialogContent,
	AlertDialogDescription,
	AlertDialogTitle,
} from "@/components/primitives/alert-dialog"
import { Button, buttonVariants } from "@/components/primitives/button"
import { isApiError } from "@/lib/api-error"
import type { User } from "../api/users.api"
import { useDeleteUserMutation } from "../hooks/delete-user.mutation"

type DeleteUserDialogProps = {
	user: User
	open: boolean
	onOpenChange: (open: boolean) => void
}

export function DeleteUserDialog({ user, open, onOpenChange }: DeleteUserDialogProps) {
	const deleteUser = useDeleteUserMutation()

	return (
		<AlertDialog
			open={open}
			onOpenChange={(next: boolean) => {
				if (deleteUser.isPending) return
				if (!next) deleteUser.reset()
				onOpenChange(next)
			}}
		>
			<AlertDialogContent className="flex flex-col gap-4">
				<AlertDialogTitle>Delete {user.name}?</AlertDialogTitle>
				<AlertDialogDescription>
					{user.name} ({user.email}) will be deleted and signed out everywhere: all their Sessions
					end. This cannot be undone.
				</AlertDialogDescription>
				{deleteUser.error && (
					<Alert variant="destructive">
						<AlertTitle>
							{isApiError(deleteUser.error) ? deleteUser.error.title : "Something went wrong"}
						</AlertTitle>
						<AlertDescription>{deleteUser.error.message}</AlertDescription>
					</Alert>
				)}
				<AlertDialogActions>
					<AlertDialogClose
						className={buttonVariants({ variant: "ghost" })}
						disabled={deleteUser.isPending}
					>
						Cancel
					</AlertDialogClose>
					<Button
						variant="destructive"
						loading={deleteUser.isPending}
						onClick={() => deleteUser.mutate(user.id, { onSuccess: () => onOpenChange(false) })}
					>
						Delete user
					</Button>
				</AlertDialogActions>
			</AlertDialogContent>
		</AlertDialog>
	)
}
