import { Button } from "@/components/primitives/button"
import { useFormContext } from "."

type SubmitButtonProps = {
	label?: string
}

export function SubmitButton({ label }: SubmitButtonProps) {
	const form = useFormContext()

	return (
		<form.Subscribe
			selector={(state) => [state.isSubmitting, state.canSubmit]}
			children={([isSubmitting, canSubmit]) => (
				<Button type="submit" loading={isSubmitting} disabled={!canSubmit}>
					{label}
				</Button>
			)}
		/>
	)
}
