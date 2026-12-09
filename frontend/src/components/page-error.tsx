import {
	IconAlertTriangle,
	IconChevronDown,
	IconWifiOff,
	type TablerIcon,
} from "@tabler/icons-react"
import { type ErrorComponentProps, Link, useRouter } from "@tanstack/react-router"
import { useRef, useState } from "react"
import { Button, buttonVariants } from "@/components/primitives/button"
import { Icon } from "@/components/primitives/icon"
import { isApiError } from "@/lib/api-error"

type ErrorView = {
	icon?: TablerIcon
	title: string
	message: string
	canRetry: boolean
}

function isNetworkError(error: { status: number; code: string }) {
	return error.code ? error.code === "network_error" : error.status === 0
}

function classify(error: unknown): ErrorView {
	if (isApiError(error)) {
		if (isNetworkError(error)) {
			return {
				icon: IconWifiOff,
				title: "Can’t reach the server",
				message: "Check your connection and try again.",
				canRetry: true,
			}
		}
		if (error.status === 403) {
			return {
				title: "You don’t have access",
				message: "Ask an Admin for access.",
				canRetry: false,
			}
		}
		if (error.status >= 500) {
			return {
				title: "Something went wrong on our end",
				message: error.message,
				canRetry: true,
			}
		}
		return {
			title: error.title || "Something went wrong",
			message: error.message || "Try again later.",
			canRetry: false,
		}
	}
	return {
		title: "Something went wrong",
		message: error instanceof Error ? error.message : String(error),
		canRetry: false,
	}
}

export function PageError({ error }: ErrorComponentProps) {
	const router = useRouter()
	const [retrying, setRetrying] = useState(false)
	const retryingRef = useRef(false)
	const { icon = IconAlertTriangle, title, message, canRetry } = classify(error)

	const handleRetry = async () => {
		if (retryingRef.current) return
		retryingRef.current = true
		setRetrying(true)
		try {
			await router.invalidate()
		} catch {
		} finally {
			retryingRef.current = false
			setRetrying(false)
		}
	}

	return (
		<div className="flex min-h-full w-full items-center justify-center p-6">
			<div className="flex w-full max-w-100 flex-col items-center gap-4">
				<div className="flex size-10 items-center justify-center rounded-md border border-border bg-card text-muted-foreground">
					<Icon icon={icon} />
				</div>
				<div role="alert" className="flex w-full flex-col items-center gap-1.5 text-center">
					<h1 className="text-lg text-foreground-strong text-balance">{title}</h1>
					<p className="text-base/normal text-muted-foreground text-pretty break-words">
						{message}
					</p>
				</div>
				<div className="flex gap-2">
					{canRetry && (
						<Button variant="primary" loading={retrying} onClick={handleRetry}>
							Retry
						</Button>
					)}
					<Link to="/" className={buttonVariants({ variant: "secondary" })}>
						Go home
					</Link>
				</div>
				{import.meta.env.DEV && <ErrorDetails error={error} />}
			</div>
		</div>
	)
}

function ErrorDetails({ error }: { error: unknown }) {
	const summary = error instanceof Error ? `${error.name}: ${error.message}` : String(error)
	const stack = error instanceof Error ? error.stack?.split("\n").slice(1).join("\n") : undefined
	return (
		<details className="group w-full">
			<summary className="flex w-fit cursor-pointer list-none items-center gap-1 rounded-sm p-1 text-xs select-none text-muted-foreground outline-none transition-colors duration-150 ease-out hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring [&::-webkit-details-marker]:hidden">
				Error details
				<Icon
					icon={IconChevronDown}
					className="-rotate-90 transition-transform duration-150 ease-out group-open:rotate-0 motion-reduce:transition-none"
				/>
			</summary>
			<div className="mt-2 flex max-h-80 w-full flex-col gap-2 overflow-auto rounded-md border border-border bg-popover p-3 font-mono text-xs/normal">
				<p className="break-words text-foreground">{summary}</p>
				{stack && <pre className="whitespace-pre text-muted-foreground">{stack}</pre>}
			</div>
		</details>
	)
}
