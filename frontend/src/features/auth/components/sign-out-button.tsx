import { Button } from "@/components/primitives/button"
import { useSignOutMutation } from "../hooks/use-sign-out.mutation"

export function SignOutButton() {
	const signOut = useSignOutMutation()
	return (
		<Button variant="secondary" disabled={signOut.isPending} onClick={() => signOut.mutate()}>
			Sign out
		</Button>
	)
}
