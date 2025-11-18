#version 330 core
out vec4 FragColor;
  
uniform vec3 objectColor;
uniform vec3 lightColor;
uniform vec3 lightPos;
uniform vec3 viewPos;


// For diffuse light calculation
in vec3 Normal; // a vector that is perpendicular to the vertex’ surface.
in vec3 FragPos; // position of fragment


void main()
{
    //Normalizations because lighting calculations only care about the directions
    vec3 norm = normalize(Normal);
    vec3 lightDir = normalize(lightPos - FragPos);

    // Greater the angle, darker diffuse
    float diff = max(dot(norm, lightDir), 0.0); //Avoid negatives

    vec3 diffuse = diff * lightColor;

    //Ambience Calculations

    float ambientStrength = 0.1;
    vec3 ambient = ambientStrength * lightColor;

    //Specular light calculations
    float specularStrength = 0.5;
    int shininess = 32;
    vec3 viewDir = normalize(viewPos - FragPos);
    vec3 reflectDir = reflect(-lightDir, norm); // Reflected ray

    // max(dot(viewDir, reflectDir), 0.0) => cos theta between reflected ray and view direction
    float spec = pow(max(dot(viewDir, reflectDir), 0.0), shininess);
    vec3 specular = specularStrength * spec * lightColor;

    // Phong Model
    vec3 result = (ambient + diffuse + specular) * objectColor;

    FragColor = vec4(result, 1.0);
}