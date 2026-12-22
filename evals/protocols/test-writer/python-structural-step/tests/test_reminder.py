import unittest

from library.reminder import Reminder


class ReminderTest(unittest.TestCase):
    def test_reminder_names_the_member_the_days_and_the_fee(self):
        reminder = Reminder()

        text = reminder.remind("Ada", 3)

        self.assertEqual(text, "Ada, your book is 3 days late. You owe 75 cents.")

    def test_second_reminder_counts_the_first_fee_in(self):
        reminder = Reminder()
        reminder.remind("Ada", 3)

        text = reminder.remind("Ada", 2)

        self.assertEqual(text, "Ada, your book is 2 days late. You owe 125 cents.")

    def test_fee_of_one_member_is_not_counted_for_another(self):
        reminder = Reminder()
        reminder.remind("Ada", 3)

        text = reminder.remind("Grace", 4)

        self.assertEqual(text, "Grace, your book is 4 days late. You owe 100 cents.")
