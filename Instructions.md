Create a web app using Go and Gin framework.
This is an application called Stackwise. It is a simple web application that allows users to create and accept rank choice forms. It stores the data in a postgres database, and uses Docker for containerization.

It should have an admin panel for managing the forms. The initial interface should accept a CSV file with a list of choices. The first column is the choice name, and the second column is the choice group, and the third column is the description. The form should also support a free text input option alongside ranking choices. The form editor should also allow a 'Top X' choice to limit the number of choices a user can rank.

The form should present the choices separated into groups, and allow the user to drag and drop the choices to rank them, as well as arrows to move choices up or down within their group. The form should also support a 'Top X' choice to limit the number of choices a user can rank.

When submitted, the form should store the user's top x ranked choices in the database along with any additional free text input provided, and display a chart of the current rankings.
