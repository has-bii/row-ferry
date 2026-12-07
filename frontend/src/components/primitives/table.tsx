import type { ComponentProps, ReactNode } from "react"

import { cn } from "@/lib/cn"

type TableProps = ComponentProps<"table"> & { containerClassName?: string }

export function Table({ className, containerClassName, ...props }: TableProps) {
	return (
		<div
			className={cn(
				"overflow-x-auto rounded-lg border border-border bg-background",
				containerClassName,
			)}
		>
			<table className={cn("w-full table-fixed border-collapse", className)} {...props} />
		</div>
	)
}

export function TableHeader({ className, ...props }: ComponentProps<"thead">) {
	return <thead className={cn("border-b border-border bg-card", className)} {...props} />
}

export function TableBody(props: ComponentProps<"tbody">) {
	return <tbody {...props} />
}

export function TableFooter({ className, ...props }: ComponentProps<"tfoot">) {
	return (
		<tfoot
			className={cn("border-t border-border bg-card text-sm text-muted-foreground", className)}
			{...props}
		/>
	)
}

export function TableRow({ className, ...props }: ComponentProps<"tr">) {
	return (
		<tr
			className={cn("h-13 border-b border-border last:border-b-0 [thead_&]:h-9", className)}
			{...props}
		/>
	)
}

export function TableHead({ className, ...props }: ComponentProps<"th">) {
	return (
		<th
			scope="col"
			className={cn(
				"h-9 truncate px-2 text-left align-middle text-xs font-medium text-muted-foreground first:pl-4 last:pr-4",
				className,
			)}
			{...props}
		/>
	)
}

export function TableCell({ className, ...props }: ComponentProps<"td">) {
	return (
		<td
			className={cn(
				"px-2 align-middle text-sm text-foreground first:pl-4 last:pr-4 [tfoot_&]:text-muted-foreground",
				className,
			)}
			{...props}
		/>
	)
}

type TableSkeletonRowsProps = { rows?: number; children: () => ReactNode }

/** Renders `rows` placeholder TableRows; `children` returns one row's cells. Set `aria-busy` on the Table while loading. */
export function TableSkeletonRows({ rows = 5, children }: TableSkeletonRowsProps) {
	const keys = Array.from({ length: rows }, (_, index) => `skeleton-${index}`)
	return keys.map((key) => <TableRow key={key}>{children()}</TableRow>)
}
