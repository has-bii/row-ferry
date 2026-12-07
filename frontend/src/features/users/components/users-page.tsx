import { IconDots, IconKey, IconPencil, IconTrash } from "@tabler/icons-react"
import { useQuery, useSuspenseQuery } from "@tanstack/react-query"
import { useState } from "react"
import { Icon } from "@/components/primitives/icon"
import {
	Menu,
	MenuContent,
	MenuItem,
	MenuSeparator,
	MenuTrigger,
} from "@/components/primitives/menu"
import { Skeleton } from "@/components/primitives/skeleton"
import {
	Table,
	TableBody,
	TableCell,
	TableHead,
	TableHeader,
	TableRow,
	TableSkeletonRows,
} from "@/components/primitives/table"
import { meQueryOptions } from "@/features/auth/queries/me.query"
import type { User } from "../api/users.api"
import { usersQueryOptions } from "../queries/users.query"
import { CreateUserDialog } from "./create-user-dialog"
import { DeleteUserDialog } from "./delete-user-dialog"
import { EditUserDialog } from "./edit-user-dialog"
import { SetPasswordDialog } from "./set-password-dialog"

const createdFormat = new Intl.DateTimeFormat("en-US", { dateStyle: "medium" })

export function UsersPage() {
	const { data: me } = useSuspenseQuery(meQueryOptions())
	const users = useQuery(usersQueryOptions())

	return (
		<div className="flex w-full max-w-244 flex-col gap-6 px-4 py-6 sm:px-6 sm:py-10">
			<div className="flex flex-wrap items-start justify-between gap-4">
				<div className="flex flex-col gap-1">
					<h1 className="m-0 text-2xl font-semibold text-foreground-strong">Users</h1>
					<p className="m-0 text-base text-muted-foreground">
						Create Users, change their Role, and set passwords.
					</p>
				</div>
				<CreateUserDialog />
			</div>
			<p className="m-0 text-sm text-muted-foreground" aria-live="polite">
				{users.data
					? `${users.data.length} ${users.data.length === 1 ? "User" : "Users"}`
					: "Loading Users…"}
			</p>
			<Table className="min-w-150" aria-label="Users" aria-busy={!users.data || undefined}>
				<TableHeader>
					<TableRow>
						<TableHead>Name</TableHead>
						<TableHead className="w-34">Role</TableHead>
						<TableHead className="w-39">Created</TableHead>
						<TableHead className="w-13">
							<span className="sr-only">Actions</span>
						</TableHead>
					</TableRow>
				</TableHeader>
				<TableBody>
					{users.data ? (
						users.data.map((user) => (
							<UserRow key={user.id} user={user} isSelf={user.id === me.id} />
						))
					) : (
						<TableSkeletonRows>{() => <UserSkeletonCells />}</TableSkeletonRows>
					)}
				</TableBody>
			</Table>
		</div>
	)
}

function UserRow({ user, isSelf }: { user: User; isSelf: boolean }) {
	return (
		<TableRow>
			<TableCell>
				<div className="flex min-w-0 flex-col gap-0.5">
					<div className="flex min-w-0 items-center gap-1.5">
						<span title={user.name} className="truncate text-sm font-medium text-foreground">
							{user.name}
						</span>
						{isSelf && (
							<span className="shrink-0 rounded-full border border-border bg-card px-2 py-0.5 text-xs font-medium text-foreground">
								You
							</span>
						)}
					</div>
					<span title={user.email} className="truncate text-xs text-muted-foreground">
						{user.email}
					</span>
				</div>
			</TableCell>
			<TableCell>
				{user.role === "admin" ? (
					<span className="rounded-sm bg-accent px-1.5 py-0.5 text-xs font-medium text-foreground">
						Admin
					</span>
				) : (
					<span className="text-sm text-muted-foreground">Member</span>
				)}
			</TableCell>
			<TableCell className="text-muted-foreground">
				{createdFormat.format(new Date(user.createdAt))}
			</TableCell>
			<TableCell>
				<div className="flex justify-center">{!isSelf && <RowMenu user={user} />}</div>
			</TableCell>
		</TableRow>
	)
}

function RowMenu({ user }: { user: User }) {
	const [editOpen, setEditOpen] = useState(false)
	const [setPasswordOpen, setSetPasswordOpen] = useState(false)
	const [deleteOpen, setDeleteOpen] = useState(false)
	return (
		<>
			<Menu>
				<MenuTrigger
					aria-label={`Actions for ${user.name}`}
					className="flex size-7 cursor-pointer items-center justify-center rounded-md text-muted-foreground outline-none hover:bg-accent hover:text-accent-foreground focus-visible:ring-2 focus-visible:ring-ring"
				>
					<Icon icon={IconDots} />
				</MenuTrigger>
				<MenuContent align="end">
					<MenuItem icon={<Icon icon={IconPencil} />} onClick={() => setEditOpen(true)}>
						Edit
					</MenuItem>
					<MenuItem icon={<Icon icon={IconKey} />} onClick={() => setSetPasswordOpen(true)}>
						Set password
					</MenuItem>
					<MenuSeparator />
					<MenuItem
						tone="destructive"
						icon={<Icon icon={IconTrash} />}
						onClick={() => setDeleteOpen(true)}
					>
						Delete
					</MenuItem>
				</MenuContent>
			</Menu>
			<EditUserDialog user={user} open={editOpen} onOpenChange={setEditOpen} />
			<SetPasswordDialog user={user} open={setPasswordOpen} onOpenChange={setSetPasswordOpen} />
			<DeleteUserDialog user={user} open={deleteOpen} onOpenChange={setDeleteOpen} />
		</>
	)
}

function UserSkeletonCells() {
	return (
		<>
			<TableCell>
				<div className="flex flex-col gap-1.5">
					<Skeleton className="h-2 w-35" />
					<Skeleton className="h-1.5 w-48" />
				</div>
			</TableCell>
			<TableCell>
				<Skeleton shape="block" className="h-5 w-13" />
			</TableCell>
			<TableCell>
				<Skeleton className="h-2 w-21" />
			</TableCell>
			<TableCell />
		</>
	)
}
