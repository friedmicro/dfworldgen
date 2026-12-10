# dfworldgen
A set of scripts and a Dockerfile to generate Dwarf Fortress worlds headless in a distributed system or on a single machine. Additionally a service to render, select a world, and download it to local or to machine.

## How this works
This works by generating a world using a container with Xvfb so we have a working display as Dwarf Fortress currently requires a display due to SDL on the world generator. Afterwards we simply run the generator with our existing presets to match what we would like (I highly recommend overwriting these if you are using this project).

Additionally there is a limit of x number of worlds per preset to be generated and the generator will run one per each preset so long as that preset is below the limit.

Once a world is generated the bmp from Dwarf Fortress is converted to a PNG and a catalog.json is generated which contains a machine readable summary of information. This summary and the image are then loaded by a web server that goes over the folder of worlds and renders all ones available to the user.

If you wish to download directly to a world then you would use the send to machine button that will set it onto a service that handles key\value pairs over http (ex https://github.com/friedmicro/automation-state) and the dedicated downloader binary to download it to your local system so you can open in whatever you wish. The downloader is just reading the world ID from the service and then downloading if from the world catalog.

## Why
I like Dwarf Fortress and a world can take hours to generate only to be opened and learn it's not even that interesting\very mundane. So I wanted a way to generate hundreds of worlds quickly by using my multiple machines without the tedium of manually copying over the files.

## How to run\install
Modify the presets as you see fit and then make any changes you need to the `Dockerfile` to run. Pass into the parameters as defined in the script and you get a world generator. For the catalog can run it with `go build .` or by modifying the `Dockerfile` to suit your needs and have it point to a directory of worlds.
>>>>>>> 4a6e851 (Add LICENSE and README.)
