import {
	IconAlertTriangle,
	IconChevronDown,
	IconWifiOff,
	type TablerIcon,
} from "@tabler/icons-react"
import { type ErrorComponentProps, Link, useRouter } from "@tanstack/react-router"
import { useState } from "react"
import { Button, buttonVariants } from "@/components/primitives/button"
import { Icon } from "@/components/primitives/icon"
import { isApiError } from "@/lib/api-error"

type Variant = {
	icon: TablerIcon
	title: string
	message: string
	retry: boolean
}

function classify(error: unknown): Variant {
	if (isApiError(error)) {
		if (error.status === 0) {
			return {
				icon: IconWifiOff,
				title: "Can’t reach the server",
				message: "Check your connection and try again.",
				retry: true,
			}
		}
		if (error.status === 403) {
			return {
				icon: IconAlertTriangle,
				title: "You don’t have access",
				message: "Ask an Admin for access.",
				retry: false,
			}
		}
		if (error.status >= 500) {
			return {
				icon: IconAlertTriangle,
				title: "Something went wrong on our end",
				message: error.message,
				retry: true,
			}
		}
		return { icon: IconAlertTriangle, title: error.title, message: error.message, retry: false }
	}
	return {
		icon: IconAlertTriangle,
		title: "Something went wrong",
		message: error instanceof Error ? error.message : String(error),
		retry: false,
	}
}

export function PageError({ error }: ErrorComponentProps) {
	const router = useRouter()
	const [retrying, setRetrying] = useState(false)
	const { icon, title, message, retry } = classify(error)

	const handleRetry = async () => {
		if (retrying) return
		setRetrying(true)
		try {
			await router.invalidate()
		} finally {
			setRetrying(false)
		}
	}

	return (
		<div role="alert" className="flex min-h-full w-full items-center justify-center p-6">
			<div className="flex w-full max-w-100 flex-col items-center gap-4">
				<div className="flex size-10 items-center justify-center rounded-md border border-border bg-card text-muted-foreground">
					<Icon icon={icon} />
				</div>
				<div className="flex w-full flex-col items-center gap-1.5 text-center">
					<h1 className="text-lg text-foreground-strong text-balance">{title}</h1>
					<p className="text-base/normal text-muted-foreground text-pretty break-words">
						{message}
					</p>
				</div>
				<div className="flex gap-2">
					{retry && (
						<Button variant="primary" loading={retrying} onClick={handleRetry}>
							Retry
						</Button>
					)}
					<Link to="/" className={buttonVariants({ variant: "secondary" })}>
						Go home
					</Link>
				</div>
				{import.meta.env.DEV && error instanceof Error && <ErrorDetails error={error} />}
			</div>
		</div>
	)
}

function ErrorDetails({ error }: { error: Error }) {
	const stack = error.stack?.split("\n").slice(1).join("\n")
	return (
		<details className="group w-full">
			<summary className="flex w-fit cursor-pointer list-none items-center gap-1 rounded-sm p-1 text-xs select-none text-muted-foreground outline-none transition-colors duration-150 ease-out hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring [&::-webkit-details-marker]:hidden">
				Error details
				<Icon
					icon={IconChevronDown}
					className="-rotate-90 transition-transform duration-150 ease-out group-open:rotate-0 motion-reduce:transition-none"
				/>
			</summary>
			<div className="mt-2 flex max-h-80 w-full flex-col gap-2 overflow-auto rounded-md border border-border bg-card p-3 font-mono text-xs/normal">
				<p className="break-words text-foreground">
					{error.name}: {error.message}
				</p>
				{stack && <pre className="whitespace-pre text-muted-foreground">{stack}</pre>}
			</div>
		</details>
	)
}
