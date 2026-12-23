Feature: Greeting people

  Scenario: Greeting one person
    Given a person called "Ada"
    When I greet them
    Then I say "Hello Ada"

  @polite
  Scenario: Sending a letter
    Given a person called "Grace"
    When I write to them
    Then the letter reads:
      """
      Dear Grace,

      I hope you are well.
      """

  Scenario Outline: Greeting in many languages
    Given a person who speaks <language>
    When I greet them
    Then I say "<greeting>"

    Examples:
      | language | greeting |
      | English  | Hello    |
      | French   | Bonjour  |
      | Swedish  | Hej      |
