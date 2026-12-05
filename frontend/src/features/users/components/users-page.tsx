import { IconDots, IconKey, IconPencil, IconTrash } from "@tabler/icons-react"
import { useQuery, useSuspenseQuery } from "@tanstack/react-query"
import { useState } from "react"
import {
	Menu,
	MenuContent,
	MenuItem,
	MenuSeparator,
	MenuTrigger,
} from "@/components/primitives/menu"
import { meQueryOptions } from "@/features/auth/queries/me.query"
import type { User } from "../api/users.api"
import { usersQueryOptions } from "../queries/users.query"
import { CreateUserDialog } from "./create-user-dialog"
import { DeleteUserDialog } from "./delete-user-dialog"
import { EditUserDialog } from "./edit-user-dialog"
import { SetPasswordDialog } from "./set-password-dialog"

const createdFormat = new Intl.DateTimeFormat("en-US", { dateStyle: "medium" })

const headerCell = "h-9 px-2 text-left align-middle text-xs font-medium text-muted-foreground"
const bodyRow = "h-13 border-b border-border last:border-b-0"
const bodyCell = "px-2 align-middle"
const skeletonKeys = ["a", "b", "c", "d", "e"]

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
					: "Loading Users..."}
			</p>
			<div className="overflow-hidden rounded-lg border border-border bg-background">
				<table
					aria-label="Users"
					aria-busy={!users.data || undefined}
					className="w-full table-fixed border-collapse"
				>
					<thead className="border-b border-border bg-card">
						<tr>
							<th scope="col" className={`${headerCell} pl-4`}>
								Name
							</th>
							<th scope="col" className={`${headerCell} w-34`}>
								Role
							</th>
							<th scope="col" className={`${headerCell} w-39`}>
								Created
							</th>
							<th scope="col" className="w-13 pr-4">
								<span className="sr-only">Actions</span>
							</th>
						</tr>
					</thead>
					<tbody>
						{users.data
							? users.data.map((user) => (
									<UserRow key={user.id} user={user} isSelf={user.id === me.id} />
								))
							: skeletonKeys.map((key) => <SkeletonRow key={key} />)}
					</tbody>
				</table>
			</div>
		</div>
	)
}

function UserRow({ user, isSelf }: { user: User; isSelf: boolean }) {
	return (
		<tr className={bodyRow}>
			<td className={`${bodyCell} pl-4`}>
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
			</td>
			<td className={bodyCell}>
				{user.role === "admin" ? (
					<span className="rounded-sm bg-accent px-1.5 py-0.5 text-xs font-medium text-foreground">
						Admin
					</span>
				) : (
					<span className="text-sm text-muted-foreground">Member</span>
				)}
			</td>
			<td className={`${bodyCell} text-sm text-muted-foreground`}>
				{createdFormat.format(new Date(user.createdAt))}
			</td>
			<td className={`${bodyCell} pr-4`}>
				<div className="flex justify-center">{!isSelf && <RowMenu user={user} />}</div>
			</td>
		</tr>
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
					<IconDots size={16} stroke={2.25} aria-hidden />
				</MenuTrigger>
				<MenuContent align="end">
					<MenuItem
						icon={<IconPencil size={16} stroke={2.25} aria-hidden />}
						onClick={() => setEditOpen(true)}
					>
						Edit
					</MenuItem>
					<MenuItem
						icon={<IconKey size={16} aria-hidden />}
						onClick={() => setSetPasswordOpen(true)}
					>
						Set password
					</MenuItem>
					<MenuSeparator />
					<MenuItem
						tone="destructive"
						icon={<IconTrash size={16} aria-hidden />}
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

function SkeletonRow() {
	return (
		<tr className={bodyRow}>
			<td className={`${bodyCell} pl-4`}>
				<div className="flex flex-col gap-1.5">
					<span className="h-2 w-35 max-w-full rounded-full bg-accent" />
					<span className="h-1.5 w-48 max-w-full rounded-full bg-accent" />
				</div>
			</td>
			<td className={bodyCell}>
				<span className="block h-5 w-13 rounded-sm bg-accent" />
			</td>
			<td className={bodyCell}>
				<span className="block h-2 w-21 rounded-full bg-accent" />
			</td>
			<td className={`${bodyCell} pr-4`} />
		</tr>
	)
}
