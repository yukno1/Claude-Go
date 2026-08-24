"""Greet a user by name.

This module provides a simple `greet()` function that prints a
personalized greeting to the console.
"""


def greet(name: str) -> None:
    """Print a greeting for *name*.

    Args:
        name: The person to greet.
    """
    message = f"Hello, {name}"
    print(message)


if __name__ == "__main__":
    greet("Claude")
