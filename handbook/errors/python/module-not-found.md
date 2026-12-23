---
title: Python can't find a package
match: 'ModuleNotFoundError: No module named '
example: 'ModuleNotFoundError: No module named ''cv2'''
---

## Cause
The package isn't installed for the Python that runs your code. It may be
installed for another Python, or in a virtual environment that isn't active.

## Fix
1. Activate the project's virtual environment, if it has one:
   - macOS and Linux: `source .venv/bin/activate`
   - Windows: `.venv\Scripts\activate`
2. Install with the same Python that runs the code:
   `python -m pip install PACKAGE`
3. The package can have another name than the module:
   - `cv2`: `opencv-python`
   - `PIL`: `Pillow`
   - `yaml`: `PyYAML`
   - `sklearn`: `scikit-learn`
   - `dotenv`: `python-dotenv`
4. If the name is one of your own folders, run the program from the project's
   main folder.
