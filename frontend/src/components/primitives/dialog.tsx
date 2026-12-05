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
import { cn } from "@/lib/cn"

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
			<DialogBackdropRoot className="fixed inset-0 z-40 bg-background/80 transition-opacity duration-200 ease-out data-starting-style:opacity-0 data-ending-style:opacity-0 data-ending-style:duration-150" />
			<DialogContentRoot
				className={cn(
					"fixed top-1/2 left-1/2 z-50 m-0 flex w-full max-w-110 -translate-x-1/2 -translate-y-1/2 flex-col gap-4 rounded-lg border border-border bg-card p-6 font-sans text-foreground outline-none transition-[opacity,scale] duration-200 ease-out data-starting-style:scale-96 data-starting-style:opacity-0 data-ending-style:scale-96 data-ending-style:opacity-0 data-ending-style:duration-150 motion-reduce:data-starting-style:scale-100 motion-reduce:data-ending-style:scale-100",
					className,
				)}
				{...props}
			>
				{children}
				<DialogClose
					aria-label="Close"
					className="absolute top-6 right-5 flex size-6 cursor-pointer items-center justify-center rounded-sm border-0 bg-transparent p-0 text-muted-foreground outline-none transition-colors duration-150 hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
				>
					<IconX size={14} stroke={2.25} aria-hidden />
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
