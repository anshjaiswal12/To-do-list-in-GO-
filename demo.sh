#!/bin/bash

echo "========================================"
echo "    Todo Manager Demo"
echo "========================================"
echo
echo "This demo will show the Todo Manager in action"
echo "by adding some sample tasks and displaying them."
echo
echo "Press Enter to start the demo..."
read

echo
echo "Starting Todo Manager CLI..."
echo
echo "Commands to be executed:"
echo "1. add \"Complete Go project\""
echo "2. add \"Review code documentation\""
echo "3. add \"Test cross-platform compatibility\""
echo "4. list"
echo "5. done 1"
echo "6. list"
echo "7. quit"
echo

echo "Starting interactive session..."
echo "add Complete Go project" > demo_input.txt
echo "add Review code documentation" >> demo_input.txt
echo "add Test cross-platform compatibility" >> demo_input.txt
echo "list" >> demo_input.txt
echo "done 1" >> demo_input.txt
echo "list" >> demo_input.txt
echo "quit" >> demo_input.txt

cat demo_input.txt | ./todo-manager

echo
echo "Demo complete! Check tasks.json for persistent data."
echo
