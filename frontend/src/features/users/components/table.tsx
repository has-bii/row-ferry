import { IconDots, IconKey, IconPencil, IconTrash } from "@tabler/icons-react"
import { createColumnHelper, metaHelper, tableFeatures, useTable } from "@tanstack/react-table"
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
} from "@/components/primitives/table"
import type { User } from "@/types/api"

export type UserAction = "update" | "set-password" | "delete"

type UsersTableMeta = {
	meId: string
	onAction: (action: UserAction, user: User) => void
}

type UsersColumnMeta = { className?: string }

const features = tableFeatures({
	tableMeta: metaHelper<UsersTableMeta>(),
	columnMeta: metaHelper<UsersColumnMeta>(),
})

const helper = createColumnHelper<typeof features, User>()

const createdFormat = new Intl.DateTimeFormat("en-US", { dateStyle: "medium" })

const columns = helper.columns([
	helper.accessor("name", {
		header: "Name",
		cell: ({ row, table }) => {
			const user = row.original
			return (
				<div className="flex min-w-0 flex-col gap-0.5">
					<div className="flex min-w-0 items-center gap-1.5">
						<span title={user.name} className="truncate text-sm font-medium text-foreground">
							{user.name}
						</span>
						{user.id === table.options.meta?.meId && (
							<span className="shrink-0 rounded-full border border-border bg-card px-2 py-0.5 text-xs font-medium text-foreground">
								You
							</span>
						)}
					</div>
					<span title={user.email} className="truncate text-xs text-muted-foreground">
						{user.email}
					</span>
				</div>
			)
		},
	}),
	helper.accessor("role", {
		header: "Role",
		meta: { className: "w-34" },
		cell: ({ getValue }) =>
			getValue() === "admin" ? (
				<span className="rounded-sm bg-accent px-1.5 py-0.5 text-xs font-medium text-foreground">
					Admin
				</span>
			) : (
				<span className="text-sm text-muted-foreground">Member</span>
			),
	}),
	helper.accessor("createdAt", {
		header: "Created",
		meta: { className: "w-39" },
		cell: ({ getValue }) => (
			<span className="text-muted-foreground">{createdFormat.format(new Date(getValue()))}</span>
		),
	}),
	helper.display({
		id: "actions",
		header: () => <span className="sr-only">Actions</span>,
		meta: { className: "w-13" },
		cell: ({ row, table }) => {
			const meta = table.options.meta
			if (!meta || row.original.id === meta.meId) return null
			return (
				<div className="flex justify-center">
					<RowMenu user={row.original} onAction={meta.onAction} />
				</div>
			)
		},
	}),
])

type UsersTableProps = UsersTableMeta & { users: User[] }

export function UsersTable({ users, meId, onAction }: UsersTableProps) {
	const table = useTable({
		features,
		columns,
		data: users,
		getRowId: (user) => user.id,
		meta: { meId, onAction },
	})

	return (
		<Table className="w-full" aria-label="Users">
			<TableHeader>
				{table.getHeaderGroups().map((group) => (
					<TableRow key={group.id}>
						{group.headers.map((header) => (
							<TableHead key={header.id} className={header.column.columnDef.meta?.className}>
								{header.isPlaceholder ? null : <table.FlexRender header={header} />}
							</TableHead>
						))}
					</TableRow>
				))}
			</TableHeader>
			<TableBody>
				{table.getRowModel().rows.map((row) => (
					<TableRow key={row.id}>
						{row.getAllCells().map((cell) => (
							<TableCell key={cell.id}>
								<table.FlexRender cell={cell} />
							</TableCell>
						))}
					</TableRow>
				))}
			</TableBody>
		</Table>
	)
}

const skeletonData: User[] = []

const skeletonKeys = Array.from({ length: 10 }, (_, i) => `skeleton-${i}`)

export function UsersTableSkeleton() {
	const table = useTable({ features, columns, data: skeletonData })
	const columnCount = table.getAllLeafColumns().length

	return (
		<Table className="w-full" aria-label="Users">
			<TableHeader>
				{table.getHeaderGroups().map((group) => (
					<TableRow key={group.id}>
						{group.headers.map((header) => (
							<TableHead key={header.id} className={header.column.columnDef.meta?.className}>
								{header.isPlaceholder ? null : <table.FlexRender header={header} />}
							</TableHead>
						))}
					</TableRow>
				))}
			</TableHeader>
			<TableBody>
				{skeletonKeys.map((key) => (
					<TableRow key={key}>
						<TableCell colSpan={columnCount}>
							<Skeleton className="h-5 w-full" />
						</TableCell>
					</TableRow>
				))}
			</TableBody>
		</Table>
	)
}

type RowMenuProps = { user: User; onAction: UsersTableMeta["onAction"] }

function RowMenu({ user, onAction }: RowMenuProps) {
	return (
		<Menu>
			<MenuTrigger
				aria-label={`Actions for ${user.name}`}
				className="flex size-7 cursor-pointer items-center justify-center rounded-md text-muted-foreground outline-none hover:bg-accent hover:text-accent-foreground focus-visible:ring-2 focus-visible:ring-ring"
			>
				<Icon icon={IconDots} />
			</MenuTrigger>
			<MenuContent align="end">
				<MenuItem icon={<Icon icon={IconPencil} />} onClick={() => onAction("update", user)}>
					Edit
				</MenuItem>
				<MenuItem icon={<Icon icon={IconKey} />} onClick={() => onAction("set-password", user)}>
					Set password
				</MenuItem>
				<MenuSeparator />
				<MenuItem
					tone="destructive"
					icon={<Icon icon={IconTrash} />}
					onClick={() => onAction("delete", user)}
				>
					Delete
				</MenuItem>
			</MenuContent>
		</Menu>
	)
}
