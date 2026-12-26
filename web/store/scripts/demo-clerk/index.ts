import Show from "./Show.astro";
import SignIn from "./SignIn.astro";
import SignUp from "./SignUp.astro";
import Link from "./Link.astro";
import MenuItems from "./MenuItems.astro";
import Button from "./UserButton.astro";

const UserButton = Object.assign(Button, { MenuItems, Link });
export { Show, SignIn, SignUp, UserButton };
