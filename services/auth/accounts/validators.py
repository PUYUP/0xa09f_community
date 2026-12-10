from django.core.exceptions import ValidationError


class LettersAndNumbersValidator:
    """
    At least one letter and one number. Symbols are allowed but never
    required: members are hobbyists, many over 30, and rules like
    "must contain #@$" mostly produce forgotten passwords.

    Letters are any Unicode letters, so non-Latin alphabets work too.
    """

    message = "Your password must contain at least one letter and one number."

    def validate(self, password: str, user=None) -> None:
        has_letter = any(c.isalpha() for c in password)
        has_number = any(c.isdigit() for c in password)
        if not (has_letter and has_number):
            raise ValidationError(self.message, code="password_letters_and_numbers")

    def get_help_text(self) -> str:
        return self.message
