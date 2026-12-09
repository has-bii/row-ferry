import { IconPlus } from "@tabler/icons-react"
import { useSuspenseQuery } from "@tanstack/react-query"
import { createFileRoute, redirect } from "@tanstack/react-router"
import { useState } from "react"
import { Button } from "@/components/primitives/button"
import { Icon } from "@/components/primitives/icon"
import { getMeQueryOptions } from "@/features/auth/api/get-me"
import { getUsersQueryOptions } from "@/features/users/api/get-users"
import { CreateUserDialog } from "@/features/users/components/create-user-dialog"
import { DeleteUserDialog } from "@/features/users/components/delete-user-dialog"
import { SetPasswordDialog } from "@/features/users/components/set-password-dialog"
import { type UserAction, UsersTable, UsersTableSkeleton } from "@/features/users/components/table"
import { UpdateUserDialog } from "@/features/users/components/update-user-dialog"
import type { User } from "@/types/api"

export const Route = createFileRoute("/_authenticated/users")({
	beforeLoad: async ({ context }) => {
		const user = await context.queryClient.query(getMeQueryOptions())
		if (user.role !== "admin") throw redirect({ to: "/" })
	},
	loader: ({ context }) => {
		return context.queryClient.query({ ...getUsersQueryOptions(), staleTime: "static" })
	},
	component: Page,
	pendingComponent: PendingPage,
})

type DialogState = {
	action: UserAction | null
	open: boolean
}

function Page() {
	const { data: me } = useSuspenseQuery(getMeQueryOptions())
	const { data: users } = useSuspenseQuery(getUsersQueryOptions())

	const [selectedUser, setSelectedUser] = useState<User | null>(null)
	const [dialogOpen, setDialogOpen] = useState<DialogState>({
		action: null,
		open: false,
	})

	const onAction = (action: UserAction, user: User) => {
		setSelectedUser(user)
		setDialogOpen({
			action: action,
			open: true,
		})
	}

	const closeDialog = () => {
		setDialogOpen((prev) => ({ ...prev, open: false }))
	}

	const isDialogOpen = (action: UserAction): boolean => {
		if (dialogOpen.action === action) return dialogOpen.open
		return false
	}

	return (
		<div className="flex w-full max-w-5xl mx-auto flex-col gap-6 px-4 py-6 sm:px-6 sm:py-10">
			<div className="flex flex-wrap items-start justify-between gap-4">
				<div className="flex flex-col gap-1">
					<h1 className="m-0 text-2xl font-semibold text-foreground-strong">Users</h1>
					<p className="m-0 text-base text-muted-foreground">
						Create Users, change their Role, and set passwords.
					</p>
				</div>
				<CreateUserDialog />
			</div>
			<UsersTable users={users} meId={me.id} onAction={onAction} />
			<UpdateUserDialog
				user={selectedUser}
				open={isDialogOpen("update")}
				onOpenChange={closeDialog}
			/>
			<SetPasswordDialog
				user={selectedUser}
				open={isDialogOpen("set-password")}
				onOpenChange={closeDialog}
			/>
			<DeleteUserDialog
				user={selectedUser}
				open={isDialogOpen("delete")}
				onOpenChange={closeDialog}
			/>
		</div>
	)
}

function PendingPage() {
	return (
		<div className="flex w-full max-w-5xl mx-auto flex-col gap-6 px-4 py-6 sm:px-6 sm:py-10">
			<div className="flex flex-wrap items-start justify-between gap-4">
				<div className="flex flex-col gap-1">
					<h1 className="m-0 text-2xl font-semibold text-foreground-strong">Users</h1>
					<p className="m-0 text-base text-muted-foreground">
						Create Users, change their Role, and set passwords.
					</p>
				</div>
				<Button disabled>
					<Icon icon={IconPlus} />
					Add user
				</Button>
			</div>
			<UsersTableSkeleton />
		</div>
	)
}
