# conquer-online-pul-to-manifest

Simple CLI tool to convert a Conquer Online `.pul` file into a JSON file containing a 2D array of image file paths. These file paths tell you which tile image is rendered into each square of the map.

## Usage

1. Open a new terminal in this directory. You can do this in Windows 11 by right-clicking in explorer and selecting "Open in Terminal".
2. Run the executable with the required arguments:
```powershell
.\bin\windows_amd64.exe "C:\Path\To\Conquer" "C:\Path\To\Conquer\map\puzzle\map.pul" > manifest.json
```
....where:
* "C:\Path\To\Conquer" is the path to your Conquer installation
* "C:\Path\To\Conquer\map\puzzle\map.pul" is the path to a `.pul` file within that Conquer install representing one of the maps in the game

Running this will generate a `manifest.json` file containing file paths - each array in that output file represents a single row of tiles, rendered left-to-right, top-to-bottom.