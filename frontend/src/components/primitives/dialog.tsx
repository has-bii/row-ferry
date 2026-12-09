import { IconX } from "@tabler/icons-react"
import {
	DialogBackdrop as DialogBackdropRoot,
	DialogClose,
	DialogContent as DialogContentRoot,
	DialogDescription as DialogDescriptionRoot,
	Dialog as DialogRoot,
	DialogTitle as DialogTitleRoot,
	DialogTrigger,
} from "@ui-sdk/react/dialog"
import type { ComponentProps, ReactNode } from "react"
import { Icon } from "@/components/primitives/icon"
import { cn } from "@/lib/cn"
import { dialogBackdropClassName, dialogContentClassName } from "./dialog-styles"

export { DialogClose, DialogRoot as Dialog, DialogTrigger }

type WithStringClassName<T> = Omit<T, "className" | "children"> & {
	className?: string
	children?: ReactNode
}

export function DialogContent({
	className,
	children,
	...props
}: WithStringClassName<ComponentProps<typeof DialogContentRoot>>) {
	return (
		<>
			<DialogBackdropRoot className={dialogBackdropClassName} />
			<DialogContentRoot className={cn(dialogContentClassName, className)} {...props}>
				{children}
				<DialogClose
					aria-label="Close"
					className="absolute top-6 right-5 flex size-6 cursor-pointer items-center justify-center rounded-sm border-0 bg-transparent p-0 text-muted-foreground outline-none transition-colors duration-150 hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
				>
					<Icon icon={IconX} />
				</DialogClose>
			</DialogContentRoot>
		</>
	)
}

export function DialogTitle({
	className,
	...props
}: WithStringClassName<ComponentProps<typeof DialogTitleRoot>>) {
	return (
		<DialogTitleRoot
			className={cn("m-0 pr-8 text-lg font-semibold text-foreground-strong", className)}
			{...props}
		/>
	)
}

export function DialogDescription({
	className,
	...props
}: WithStringClassName<ComponentProps<typeof DialogDescriptionRoot>>) {
	return (
		<DialogDescriptionRoot
			className={cn("m-0 text-base text-muted-foreground", className)}
			{...props}
		/>
	)
}
