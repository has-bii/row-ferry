import {
	IconAlertCircle,
	IconAlertTriangle,
	IconCircleCheck,
	IconInfoCircle,
	type TablerIcon,
} from "@tabler/icons-react"
import { cva, type VariantProps } from "class-variance-authority"
import type { ComponentProps } from "react"

import { Icon } from "@/components/primitives/icon"
import { cn } from "@/lib/cn"

const alertVariants = cva("flex gap-2 rounded-md border px-3 py-2.5 font-sans text-foreground", {
	variants: {
		variant: {
			destructive: "border-destructive bg-destructive-subtle [&>svg]:text-destructive",
			success: "border-success bg-success-subtle [&>svg]:text-success",
			info: "border-info bg-info-subtle [&>svg]:text-info",
			warning: "border-warning bg-warning-subtle [&>svg]:text-warning",
		},
	},
})

type AlertVariant = NonNullable<VariantProps<typeof alertVariants>["variant"]>

const icons: Record<AlertVariant, TablerIcon> = {
	destructive: IconAlertCircle,
	success: IconCircleCheck,
	info: IconInfoCircle,
	warning: IconAlertTriangle,
}

const roles: Record<AlertVariant, "alert" | "status"> = {
	destructive: "alert",
	warning: "alert",
	success: "status",
	info: "status",
}

export type AlertProps = ComponentProps<"div"> & { variant: AlertVariant }

export function Alert({ variant, role, className, children, ...props }: AlertProps) {
	const glyph = icons[variant]
	return (
		<div
			role={role ?? roles[variant]}
			className={cn(alertVariants({ variant }), className)}
			{...props}
		>
			<Icon icon={glyph} className="shrink-0" />
			<div className="flex min-w-0 flex-1 flex-col gap-0.5">{children}</div>
		</div>
	)
}

export function AlertTitle({ className, ...props }: ComponentProps<"p">) {
	return <p className={cn("m-0 text-sm leading-4 font-semibold", className)} {...props} />
}

export function AlertDescription({ className, ...props }: ComponentProps<"p">) {
	return <p className={cn("m-0 text-sm leading-4 text-muted-foreground", className)} {...props} />
}
