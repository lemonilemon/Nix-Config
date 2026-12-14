## Running Code on Colab
This machine is a laptop. Run Jupyter notebooks and compute-heavy Python on Google Colab through the `colab` MCP server, not locally. Compute-heavy means model training or inference, large data processing, and anything that needs a GPU or more than a couple of GB of RAM.
- Call `open_colab_browser_connection` first. It opens a Colab tab in my browser and returns `true` once that tab connects; the notebook tools (`add_code_cell`, `run_code_cell`, `get_cells`, ...) only appear after that. If it returns `false`, ask me to sign in to Colab or allow the connection in the tab, then call it again.
- To run a local `.ipynb`, recreate its cells in order in the Colab notebook with `add_text_cell` and `add_code_cell`, then run them there instead of starting a local Jupyter kernel.
- The runtime cannot see local files. Fetch data inside a cell (URL, Drive, `pip install`), and report results from cell output.
- Colab can recycle the runtime, and its disk goes with it. For long jobs such as training, mount Drive (`drive.mount('/content/drive')`; I approve the prompt in the tab) and save checkpoints and results there as you go.
- If the work needs a GPU, check with `!nvidia-smi` in a cell; if there is none, ask me to change the runtime type in the Colab UI.
- Builds, tests, linters, formatters, git, and quick one-off snippets still run locally.
