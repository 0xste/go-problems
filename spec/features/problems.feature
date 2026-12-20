Feature: Problem details for HTTP APIs
  Errors are returned as problem documents, as described by RFC 7807 (https://www.rfc-editor.org/rfc/rfc7807).

  Scenario: A problem describes what went wrong
    Given a problem of type "https://example.com/probs/out-of-credit" with title "You do not have enough credit", status 403 and detail "Balance is 30"
    When it is sent as a response
    Then the response status is 403
    And the response is "application/problem+json"
    And the member "type" is "https://example.com/probs/out-of-credit"
    And the member "title" is "You do not have enough credit"
    And the member "detail" is "Balance is 30"

  Scenario: A problem carries extension members
    Given a problem of type "about:blank" with title "Forbidden", status 403 and detail "Balance is 30"
    And it has the extension "account" set to "abc"
    When it is sent as a response
    Then the member "account" is "abc"

  Scenario Outline: An extension cannot replace a standard member
    Given a problem of type "about:blank" with title "Forbidden", status 403 and detail "Balance is 30"
    Then adding the extension "<member>" is refused

    Examples:
      | member   |
      | type     |
      | title    |
      | status   |
      | detail   |
      | instance |

  Scenario: A crash is reported without internal details
    Given a handler that panics with "password for db-7 rejected"
    When a client requests "/orders"
    Then the response status is 500
    And the response is "application/problem+json"
    And the member "instance" is "/orders"
    And the response does not mention "db-7"
