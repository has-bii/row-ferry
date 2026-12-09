import {
	AlertDialog,
	AlertDialogActions,
	AlertDialogClose,
	AlertDialogContent,
	AlertDialogDescription,
	AlertDialogTitle,
} from "@/components/primitives/alert-dialog"
import { Button } from "@/components/primitives/button"
import type { User } from "@/types/api"
import { useDeleteUser } from "../api/delete-user"
import { ServerErrorAlert } from "./form-errors"

type DeleteUserDialogProps = {
	user: User | null
	open: boolean
	onOpenChange: (open: boolean) => void
}

export function DeleteUserDialog({ user, open, onOpenChange }: DeleteUserDialogProps) {
	const mutation = useDeleteUser({
		mutationConfig: {
			onSuccess: () => {
				onOpenChange(false)
			},
		},
	})
	const saving = mutation.isPending
	return (
		<AlertDialog
			open={open}
			onOpenChange={(next: boolean) => {
				if (saving) return
				if (!next) mutation.reset()
				onOpenChange(next)
			}}
		>
			<AlertDialogContent>
				{user && (
					<>
						<div className="flex flex-col gap-2">
							<AlertDialogTitle>Delete {user.name}?</AlertDialogTitle>
							<AlertDialogDescription>
								{user.name} ({user.email}) will be deleted and signed out everywhere: all their
								Sessions end. This cannot be undone.
							</AlertDialogDescription>
						</div>
						<ServerErrorAlert error={mutation.error} />
						<AlertDialogActions>
							<AlertDialogClose
								render={<Button type="button" variant="secondary" />}
								disabled={saving}
							>
								Cancel
							</AlertDialogClose>
							<Button
								variant="destructive"
								loading={saving}
								onClick={() => mutation.mutate({ userId: user.id })}
							>
								Delete user
							</Button>
						</AlertDialogActions>
					</>
				)}
			</AlertDialogContent>
		</AlertDialog>
	)
}
