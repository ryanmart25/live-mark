# live-mark
A tool for adding pins to a map in Google My Maps. This is intended for people who want a way to quickly track locations of personal importance.

## Installation 
Until I figure out how to distribute executables, you will have to build it from source.
1. [Install Go](https://go.dev/)
2. Clone the repository
   Copy the link, then run `git clone <link>`.
3. Navigate to `live-mark/scripts/`, then run the build script that correlates to your operating system. If you are on MacOS, run `build-macos`. If you are on windows 11, run `build-windows`, if you are on linux, run `build-linux`. 
4. After a successful build, you can navigate to `live-mark/scripts` to find the executable. Run the executable.
## Usage
live-mark generates a `kml` file, which can viewed by importing it into My Maps. I plan to expose a website where authenticated people can have a UI to edit and download their own KML files.  
