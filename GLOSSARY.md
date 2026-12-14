# Go Starter Kit glossary

**HTTP starter kit** — A working web application that developers adapt to a new service. It demonstrates the full request lifecycle rather than serving as a general Go project template.

**Controller** — The HTTP boundary. It translates a request into an operation for a **service** and translates the result into an HTTP response.

**Service** — The layer responsible for business rules and coordinating operations. It relies on a **repository** for data access.

**Repository** — The layer responsible for storing and retrieving application data.

**Feature module** — The owner of a business capability, including its HTTP operations and data access rules.

**Accessor** — A set of operations a **feature module** explicitly shares with other modules. The caller owns the transaction when several operations must succeed or fail together.

**Project** — A named collection of **tasks**. A project can start empty or be created together with its initial tasks.

**Task** — A unit of work with a title and completion state. A task can stand alone or belong to one **project**.

**Request context** — Information scoped to one request, including its trace identifier and, when known, tenant and user identifiers. It follows the request through the **controller**, **service**, and **repository**.

**Full-request integration test** — A test that exercises an HTTP request through the application layers and verifies the response. An external service can be replaced with a test double without bypassing those layers.

**Live configuration reload** — A change to a supported setting takes effect in the running application without a process restart. Detecting a file change or restarting a development server does not count as a reload.
