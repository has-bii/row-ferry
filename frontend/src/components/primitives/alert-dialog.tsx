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
import { dialogBackdropClassName, dialogContentClassName } from "./dialog-styles"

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
			<AlertDialogBackdropRoot className={dialogBackdropClassName} />
			<AlertDialogContentRoot className={cn(dialogContentClassName, className)} {...props} />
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
