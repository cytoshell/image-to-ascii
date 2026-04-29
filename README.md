# Image to Ascii
This script converts an image to ascii characters.

## How Does it Work?

The script starts by initializing the ascii characters from darkest to lightest. It then opens the file, decodes the image and then get the boundaries and aspect ration. The image gets scaled with the aspect ratio and then it determins the sampling steps. It the loops through the height and width, mapping to the original image coordinates for each picel, getting the pixel color, computing the bightness and then converting that to an ASCII character. 

## Sample input/Output
From another file, I run the ImageToASCII function with the parameters *image name* and *quality*. The higher you set the quality, the larger the output will be, so you may have to scale your terminal down with larger sizes. 

### 100

#### Input
<img width="1080" height="1080" alt="test1" src="https://github.com/user-attachments/assets/6a4c3593-66a3-4cfb-82e9-deca8bc453d3" />

#### Output
`ImageToASCII("lob.jpg", 100)`
<img width="715" height="652" alt="image" src="https://github.com/user-attachments/assets/195999e2-ca24-4444-a4ae-ece8865816f5" />

### 200

#### Input
<img width="637" height="532" alt="test" src="https://github.com/user-attachments/assets/4c2b5869-4c79-479a-aa4e-8f5fe67f6e6a" />

#### Output
`ImageToASCII("rat.jpg", 200)`
<img width="1413" height="1099" alt="image" src="https://github.com/user-attachments/assets/b87fd061-5a2d-4fdd-8f35-70a8d438da4f" />

#### Input
<img width="2500" height="2500" alt="test2" src="https://github.com/user-attachments/assets/c1012d5b-9590-4b8c-ba21-2bf7e82564e3" />

#### Output
`ImageToASCII("bear.png", 200)`
<img width="1017" height="1012" alt="image" src="https://github.com/user-attachments/assets/c094bee6-05c4-409d-86ec-65ac1b771505" />

### 500

#### Input
<img width="1199" height="1173" alt="would" src="https://github.com/user-attachments/assets/f82ab62e-b8a0-4456-9cef-1db586b8ba71" />

#### Output
`ImageToASCII("would.jpg", 500)`
<img width="1018" height="991" alt="image" src="https://github.com/user-attachments/assets/79cf4db0-2679-4481-9565-80fc1bb526b7" />
