import { useSelector } from "@tanstack/react-form"
import { useFormContext } from "."

export function useIsSubmitting() {
	const form = useFormContext()
	return useSelector(form.store, (state) => state.isSubmitting)
}
