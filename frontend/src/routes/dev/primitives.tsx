import { IconLogout, IconSettings } from "@tabler/icons-react"
import { createFileRoute, notFound } from "@tanstack/react-router"
import type { ReactNode } from "react"

import { Alert, AlertDescription, AlertTitle } from "@/components/primitives/alert"
import {
	AlertDialog,
	AlertDialogActions,
	AlertDialogClose,
	AlertDialogContent,
	AlertDialogDescription,
	AlertDialogTitle,
	AlertDialogTrigger,
} from "@/components/primitives/alert-dialog"
import { Badge } from "@/components/primitives/badge"
import { Button, buttonVariants } from "@/components/primitives/button"
import { Card, CardDescription, CardTitle } from "@/components/primitives/card"
import { Checkbox } from "@/components/primitives/checkbox"
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogTitle,
	DialogTrigger,
} from "@/components/primitives/dialog"
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/primitives/field"
import { Input } from "@/components/primitives/input"
import {
	Menu,
	MenuContent,
	MenuItem,
	MenuSeparator,
	MenuTrigger,
} from "@/components/primitives/menu"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/primitives/popover"
import { Select, SelectContent, SelectItem, SelectTrigger } from "@/components/primitives/select"

export const Route = createFileRoute("/dev/primitives")({
	beforeLoad: () => {
		if (!import.meta.env.DEV) throw notFound()
	},
	component: Primitives,
})

const popoverSides = ["top", "right", "bottom", "left"] as const
const popoverAligns = ["start", "center", "end"] as const

const writeModes = [
	{ value: "insert", label: "Insert" },
	{ value: "upsert", label: "Upsert" },
]

function Specimen({ title, children }: { title: string; children: ReactNode }) {
	return (
		<section className="flex flex-col gap-3">
			<h2 className="m-0 text-sm font-medium text-muted-foreground">{title}</h2>
			<div className="flex flex-wrap items-center gap-5">{children}</div>
		</section>
	)
}

function Primitives() {
	return (
		<main className="flex min-h-screen flex-col gap-10 bg-background p-10 font-sans text-foreground">
			<Specimen title="Button">
				<Button variant="primary">Run now</Button>
				<Button variant="secondary">Run now</Button>
				<Button variant="ghost">Run now</Button>
				<Button variant="destructive">Delete</Button>
				<Button variant="primary" disabled>
					Run now
				</Button>
				<Button variant="secondary" disabled>
					Run now
				</Button>
				<Button variant="ghost" disabled>
					Run now
				</Button>
				<Button variant="destructive" disabled>
					Delete
				</Button>
			</Specimen>

			<Specimen title="Input">
				<Input defaultValue="orders_sync" aria-label="Default" />
				<Input defaultValue="orders_sync" disabled aria-label="Disabled" />
				<Input defaultValue="orders sync" aria-invalid aria-label="Error" />
			</Specimen>

			<Specimen title="Select">
				<Select items={writeModes} defaultValue="upsert">
					<SelectTrigger aria-label="Default" />
					<SelectContent>
						{writeModes.map((mode) => (
							<SelectItem key={mode.value} value={mode.value}>
								{mode.label}
							</SelectItem>
						))}
					</SelectContent>
				</Select>
				<Select items={writeModes} defaultValue="upsert" disabled>
					<SelectTrigger aria-label="Disabled" />
				</Select>
				<Select items={writeModes} placeholder="Select a Connection">
					<SelectTrigger aria-label="Error" aria-invalid />
					<SelectContent>
						{writeModes.map((mode) => (
							<SelectItem key={mode.value} value={mode.value}>
								{mode.label}
							</SelectItem>
						))}
					</SelectContent>
				</Select>
			</Specimen>

			<Specimen title="Checkbox">
				<Checkbox aria-label="Unchecked" />
				<Checkbox aria-label="Checked" defaultChecked />
				<Checkbox aria-label="Disabled" disabled />
			</Specimen>

			<Specimen title="Field">
				<Field name="transferName">
					<FieldLabel>Transfer name</FieldLabel>
					<Input defaultValue="orders_sync" />
					<FieldDescription>Shown in the Run history.</FieldDescription>
				</Field>
				<Field name="transferNameError" invalid>
					<FieldLabel>Transfer name</FieldLabel>
					<Input defaultValue="orders sync" />
					<FieldError match>Use letters, numbers and underscores.</FieldError>
				</Field>
				<Field name="transferNameDisabled" disabled>
					<FieldLabel>Transfer name</FieldLabel>
					<Input defaultValue="orders_sync" />
					<FieldDescription>Shown in the Run history.</FieldDescription>
				</Field>
				<Field name="writeMode">
					<FieldLabel>Write mode</FieldLabel>
					<Select items={writeModes} defaultValue="upsert">
						<SelectTrigger />
						<SelectContent>
							{writeModes.map((mode) => (
								<SelectItem key={mode.value} value={mode.value}>
									{mode.label}
								</SelectItem>
							))}
						</SelectContent>
					</Select>
					<FieldDescription>Upsert updates rows that already exist.</FieldDescription>
				</Field>
				<Field name="truncate">
					<FieldLabel>
						<Checkbox />
						Truncate before load
					</FieldLabel>
					<FieldDescription>Deletes every row in the destination table first.</FieldDescription>
				</Field>
			</Specimen>

			<Specimen title="Alert">
				<div className="flex w-90 flex-col gap-3">
					<Alert variant="destructive">
						<AlertTitle>Email or password is incorrect.</AlertTitle>
					</Alert>
					<Alert variant="destructive">
						<AlertTitle>Email or password is incorrect.</AlertTitle>
						<AlertDescription>Check your email and password, then try again.</AlertDescription>
					</Alert>
					<Alert variant="success">
						<AlertTitle>User created.</AlertTitle>
						<AlertDescription>They can sign in with the password you set.</AlertDescription>
					</Alert>
					<Alert variant="info">
						<AlertTitle>The next Run starts at 02:00.</AlertTitle>
						<AlertDescription>Transfers queued before then run in order.</AlertDescription>
					</Alert>
					<Alert variant="warning">
						<AlertTitle>Destination Connection is slow to respond.</AlertTitle>
						<AlertDescription>Runs may take longer than usual.</AlertDescription>
					</Alert>
				</div>
			</Specimen>

			<Specimen title="Badge">
				<Badge tone="success">Succeeded</Badge>
				<Badge tone="destructive">Failed</Badge>
				<Badge tone="neutral">Skipped</Badge>
				<Badge tone="info">Running</Badge>
				<Badge tone="warning">Paused</Badge>
			</Specimen>

			<Specimen title="Card">
				<Card className="w-80">
					<CardTitle>Warehouse</CardTitle>
					<CardDescription>PostgreSQL · public Connection</CardDescription>
				</Card>
			</Specimen>

			<Specimen title="Dialog">
				<Dialog>
					<DialogTrigger className={buttonVariants({ variant: "secondary" })}>
						Edit Connection
					</DialogTrigger>
					<DialogContent>
						<DialogTitle>Edit Connection</DialogTitle>
						<DialogDescription>
							Changes apply to the next Run of every Transfer that uses it.
						</DialogDescription>
						<Input defaultValue="warehouse" aria-label="Name" className="max-w-none" />
					</DialogContent>
				</Dialog>
				<AlertDialog>
					<AlertDialogTrigger className={buttonVariants({ variant: "destructive" })}>
						Delete Transfer
					</AlertDialogTrigger>
					<AlertDialogContent>
						<AlertDialogTitle>Delete Transfer?</AlertDialogTitle>
						<AlertDialogDescription>
							Nightly orders sync and its Run history will be deleted. This cannot be undone.
						</AlertDialogDescription>
						<AlertDialogActions>
							<AlertDialogClose className={buttonVariants({ variant: "secondary" })}>
								Cancel
							</AlertDialogClose>
							<AlertDialogClose
								className={buttonVariants({ variant: "destructive" })}
								value="confirm"
							>
								Delete
							</AlertDialogClose>
						</AlertDialogActions>
					</AlertDialogContent>
				</AlertDialog>
			</Specimen>
			<Specimen title="Popover">
				<div className="grid grid-cols-3 gap-3">
					{popoverSides.flatMap((side) =>
						popoverAligns.map((align) => (
							<Popover key={`${side}-${align}`}>
								<PopoverTrigger className={buttonVariants({ variant: "secondary" })}>
									{side} / {align}
								</PopoverTrigger>
								<PopoverContent side={side} align={align}>
									Popover content
								</PopoverContent>
							</Popover>
						)),
					)}
				</div>
			</Specimen>

			<Specimen title="Menu">
				<Menu>
					<MenuTrigger className={buttonVariants({ variant: "secondary" })}>Account</MenuTrigger>
					<MenuContent>
						<MenuItem value="settings" icon={<IconSettings size={16} stroke={2.25} aria-hidden />}>
							Settings
						</MenuItem>
						<MenuItem value="export" disabled>
							Export
						</MenuItem>
						<MenuSeparator />
						<MenuItem
							value="sign-out"
							tone="destructive"
							icon={<IconLogout size={16} stroke={2.25} aria-hidden />}
						>
							Sign out
						</MenuItem>
					</MenuContent>
				</Menu>
			</Specimen>
		</main>
	)
}
