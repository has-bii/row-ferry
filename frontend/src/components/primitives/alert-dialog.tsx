import {
	AlertDialogBackdrop as AlertDialogBackdropRoot,
	AlertDialogClose,
	AlertDialogContent as AlertDialogContentRoot,
	AlertDialogDescription as AlertDialogDescriptionRoot,
	AlertDialog as AlertDialogRoot,
	AlertDialogTitle as AlertDialogTitleRoot,
	AlertDialogTrigger,
} from "@ui-sdk/react/alert-dialog"
import type { ComponentProps, ReactNode } from "react"

import { cn } from "@/lib/cn"

export { AlertDialogClose, AlertDialogRoot as AlertDialog, AlertDialogTrigger }

type WithStringClassName<T> = Omit<T, "className" | "children"> & {
	className?: string
	children?: ReactNode
}

export function AlertDialogContent({
	className,
	...props
}: WithStringClassName<ComponentProps<typeof AlertDialogContentRoot>>) {
	return (
		<>
			<AlertDialogBackdropRoot className="fixed inset-0 z-40 bg-background/80 transition-opacity duration-200 ease-out data-starting-style:opacity-0 data-ending-style:opacity-0 data-ending-style:duration-150" />
			<AlertDialogContentRoot
				className={cn(
					"fixed top-1/2 left-1/2 z-50 m-0 flex w-full max-w-110 -translate-x-1/2 -translate-y-1/2 flex-col gap-4 rounded-lg border border-border bg-card p-6 font-sans text-foreground outline-none transition-[opacity,scale] duration-200 ease-out data-starting-style:scale-96 data-starting-style:opacity-0 data-ending-style:scale-96 data-ending-style:opacity-0 data-ending-style:duration-150 motion-reduce:data-starting-style:scale-100 motion-reduce:data-ending-style:scale-100",
					className,
				)}
				{...props}
			/>
		</>
	)
}

export function AlertDialogTitle({
	className,
	...props
}: WithStringClassName<ComponentProps<typeof AlertDialogTitleRoot>>) {
	return (
		<AlertDialogTitleRoot
			className={cn("m-0 text-lg font-semibold text-foreground-strong", className)}
			{...props}
		/>
	)
}

export function AlertDialogDescription({
	className,
	...props
}: WithStringClassName<ComponentProps<typeof AlertDialogDescriptionRoot>>) {
	return (
		<AlertDialogDescriptionRoot
			className={cn("m-0 text-base text-muted-foreground", className)}
			{...props}
		/>
	)
}

export function AlertDialogActions({ className, ...props }: ComponentProps<"div">) {
	return <div className={cn("flex justify-end gap-2", className)} {...props} />
}
